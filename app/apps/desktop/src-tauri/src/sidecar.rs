use std::{
    fs,
    io::{BufRead, BufReader, Read},
    path::{Path, PathBuf},
    process::{Child, Command, Stdio},
    sync::{mpsc, Arc, Mutex},
    thread,
    time::Duration,
};

use reqwest::{blocking::Client, Method, Url};
use serde::{de::DeserializeOwned, Deserialize, Serialize};
use tauri::{AppHandle, Manager, State};
use uuid::Uuid;

const STARTUP_TIMEOUT: Duration = Duration::from_secs(10);

#[derive(Clone)]
pub struct SidecarClient {
    process: Arc<SidecarProcess>,
}

struct SidecarProcess {
    child: Mutex<Child>,
    address: Url,
    token: String,
    client: Client,
}

#[derive(Deserialize)]
struct Bootstrap {
    address: String,
}

#[derive(Serialize, Deserialize)]
#[serde(rename_all = "camelCase")]
pub struct PackageSummary {
    id: String,
    name: String,
    abbreviation: String,
    version: String,
    license_name: String,
    license_summary: String,
    source_url: String,
    license_url: String,
    territorial_notice: Option<String>,
    installed: bool,
    package_size_bytes: Option<u64>,
    estimated_download_size_bytes: u64,
    checksum: Option<String>,
    status_message: Option<String>,
    requires_territorial_confirmation: bool,
}

#[derive(Serialize, Deserialize)]
pub struct LocalTranslation {
    id: String,
    local_title: String,
    local_abbreviation: String,
    language_tag: String,
}

#[derive(Serialize, Deserialize)]
pub struct LocalPassage {
    reference: String,
    content: String,
}

#[derive(Deserialize)]
struct ChapterVerseResponse {
    verses: Vec<u32>,
}

#[derive(Deserialize)]
struct ErrorResponse {
    error: String,
}

impl SidecarClient {
    pub fn launch(app: &AppHandle) -> Result<Self, String> {
        let executable = resolve_executable(app)?;
        let data_directory = app
            .path()
            .config_dir()
            .map_err(|error| format!("resolve BibleStage data directory: {error}"))?
            .join("BibleStage");
        fs::create_dir_all(&data_directory)
            .map_err(|error| format!("create BibleStage data directory: {error}"))?;
        let client = Client::builder()
            .timeout(Duration::from_secs(120))
            .build()
            .map_err(|error| format!("configure local BibleStage sidecar client: {error}"))?;

        let token = Uuid::new_v4().simple().to_string();
        let mut child = Command::new(&executable)
            .env("BIBLESTAGE_SIDECAR_TOKEN", &token)
            .env("BIBLESTAGE_DATA_DIR", &data_directory)
            .stdin(Stdio::null())
            .stdout(Stdio::piped())
            .stderr(Stdio::inherit())
            .spawn()
            .map_err(|error| format!("start local BibleStage Go sidecar: {error}"))?;
        let stdout = match child.stdout.take() {
            Some(stdout) => stdout,
            None => {
                stop_child(&mut child);
                return Err("local BibleStage sidecar did not provide startup output".to_string());
            }
        };
        let (sender, receiver) = mpsc::channel();
        thread::spawn(move || {
            let mut reader = BufReader::new(stdout);
            let mut line = String::new();
            let result = reader.read_line(&mut line).map(|_| line);
            let _ = sender.send(result);
        });

        let bootstrap_line = match receiver.recv_timeout(STARTUP_TIMEOUT) {
            Ok(Ok(line)) if !line.trim().is_empty() => line,
            Ok(Ok(_)) => {
                stop_child(&mut child);
                return Err(
                    "local BibleStage sidecar exited before announcing its address".to_string(),
                );
            }
            Ok(Err(error)) => {
                stop_child(&mut child);
                return Err(format!(
                    "read local BibleStage sidecar startup response: {error}"
                ));
            }
            Err(error) => {
                stop_child(&mut child);
                return Err(format!(
                    "local BibleStage sidecar startup timed out: {error}"
                ));
            }
        };
        let bootstrap: Bootstrap = match serde_json::from_str(&bootstrap_line) {
            Ok(value) => value,
            Err(error) => {
                stop_child(&mut child);
                return Err(format!(
                    "parse local BibleStage sidecar startup response: {error}"
                ));
            }
        };
        let address = match Url::parse(&bootstrap.address) {
            Ok(address) => address,
            Err(error) => {
                stop_child(&mut child);
                return Err(format!("parse local BibleStage sidecar address: {error}"));
            }
        };
        if address.scheme() != "http"
            || address.host_str() != Some("127.0.0.1")
            || address.port().is_none()
        {
            stop_child(&mut child);
            return Err(
                "local BibleStage sidecar announced an invalid loopback address".to_string(),
            );
        }

        let process = Arc::new(SidecarProcess {
            child: Mutex::new(child),
            address,
            token,
            client,
        });
        let sidecar = Self { process };
        sidecar.get::<serde_json::Value>(&["healthz"])?;
        Ok(sidecar)
    }

    fn get<T: DeserializeOwned>(&self, segments: &[&str]) -> Result<T, String> {
        self.request(Method::GET, segments, None::<&serde_json::Value>)
    }

    fn post<T: DeserializeOwned, B: Serialize>(
        &self,
        segments: &[&str],
        body: &B,
    ) -> Result<T, String> {
        self.request(Method::POST, segments, Some(body))
    }

    fn request<T: DeserializeOwned, B: Serialize>(
        &self,
        method: Method,
        segments: &[&str],
        body: Option<&B>,
    ) -> Result<T, String> {
        let mut endpoint = self.process.address.clone();
        endpoint
            .path_segments_mut()
            .map_err(|_| "invalid local sidecar base URL".to_string())?
            .pop_if_empty()
            .extend(["v1"].into_iter().chain(segments.iter().copied()));

        let mut request = self
            .process
            .client
            .request(method, endpoint)
            .bearer_auth(&self.process.token);
        if let Some(body) = body {
            request = request.json(body);
        }
        let mut response = request
            .send()
            .map_err(|error| format!("communicate with local BibleStage sidecar: {error}"))?;
        if !response.status().is_success() {
            let mut body = String::new();
            let _ = response.read_to_string(&mut body);
            let message = serde_json::from_str::<ErrorResponse>(&body)
                .map(|payload| payload.error)
                .unwrap_or_else(|_| format!("local sidecar returned HTTP {}", response.status()));
            return Err(message);
        }
        response
            .json()
            .map_err(|error| format!("read local BibleStage sidecar response: {error}"))
    }

    pub fn list_packages(&self) -> Result<Vec<PackageSummary>, String> {
        self.get(&["bible", "packages"])
    }

    pub fn list_installed(&self) -> Result<Vec<LocalTranslation>, String> {
        self.get(&["bible", "installed"])
    }

    pub fn bible_index(&self, translation_id: String) -> Result<serde_json::Value, String> {
        self.get(&["bible", &translation_id, "index"])
    }

    pub fn install_package(
        &self,
        package_id: String,
        user_confirmed_territorial_rights: bool,
    ) -> Result<PackageSummary, String> {
        self.post(
            &["bible", "packages", &package_id, "install"],
            &serde_json::json!({
                "userConfirmedTerritorialRights": user_confirmed_territorial_rights
            }),
        )
    }

    pub fn chapter_verses(
        &self,
        translation_id: String,
        book_code: String,
        chapter: u32,
    ) -> Result<Vec<u32>, String> {
        let response: ChapterVerseResponse = self.get(&[
            "bible",
            &translation_id,
            "chapters",
            &book_code,
            &chapter.to_string(),
            "verses",
        ])?;
        Ok(response.verses)
    }

    pub fn passage(
        &self,
        translation_id: String,
        reference: String,
    ) -> Result<LocalPassage, String> {
        self.get(&["bible", &translation_id, "passages", &reference])
    }
}

impl Drop for SidecarProcess {
    fn drop(&mut self) {
        if let Ok(child) = self.child.get_mut() {
            stop_child(child);
        }
    }
}

fn resolve_executable(app: &AppHandle) -> Result<PathBuf, String> {
    let executable_name = if cfg!(target_os = "windows") {
        "biblestage-sidecar.exe"
    } else {
        "biblestage-sidecar"
    };
    let development_path = Path::new(env!("CARGO_MANIFEST_DIR"))
        .join("resources")
        .join("sidecar")
        .join(executable_name);
    if development_path.is_file() {
        return Ok(development_path);
    }
    let bundled_path = app
        .path()
        .resource_dir()
        .map_err(|error| format!("resolve application resources: {error}"))?
        .join("resources")
        .join("sidecar")
        .join(executable_name);
    if bundled_path.is_file() {
        return Ok(bundled_path);
    }
    Err(format!(
        "Go sidecar binary is missing at {}. Build it with npm run sidecar:build.",
        development_path.display()
    ))
}

fn stop_child(child: &mut Child) {
    let _ = child.kill();
    let _ = child.wait();
}

#[tauri::command]
pub async fn list_bible_packages(
    sidecar: State<'_, SidecarClient>,
) -> Result<Vec<PackageSummary>, String> {
    let sidecar = sidecar.inner().clone();
    tauri::async_runtime::spawn_blocking(move || sidecar.list_packages())
        .await
        .map_err(|error| format!("Bible package catalogue task failed: {error}"))?
}

#[tauri::command]
pub async fn list_installed_bibles(
    sidecar: State<'_, SidecarClient>,
) -> Result<Vec<LocalTranslation>, String> {
    let sidecar = sidecar.inner().clone();
    tauri::async_runtime::spawn_blocking(move || sidecar.list_installed())
        .await
        .map_err(|error| format!("installed Bible listing task failed: {error}"))?
}

#[tauri::command]
pub async fn get_bible_index(
    sidecar: State<'_, SidecarClient>,
    translation_id: String,
) -> Result<serde_json::Value, String> {
    let sidecar = sidecar.inner().clone();
    tauri::async_runtime::spawn_blocking(move || sidecar.bible_index(translation_id))
        .await
        .map_err(|error| format!("Bible content index task failed: {error}"))?
}

#[tauri::command]
pub async fn install_bible_package(
    sidecar: State<'_, SidecarClient>,
    package_id: String,
    user_confirmed_territorial_rights: bool,
) -> Result<PackageSummary, String> {
    let sidecar = sidecar.inner().clone();
    tauri::async_runtime::spawn_blocking(move || {
        sidecar.install_package(package_id, user_confirmed_territorial_rights)
    })
    .await
    .map_err(|error| format!("Bible package installation task failed: {error}"))?
}

#[tauri::command]
pub async fn get_bible_chapter_verses(
    sidecar: State<'_, SidecarClient>,
    translation_id: String,
    book_code: String,
    chapter: u32,
) -> Result<Vec<u32>, String> {
    let sidecar = sidecar.inner().clone();
    tauri::async_runtime::spawn_blocking(move || {
        sidecar.chapter_verses(translation_id, book_code, chapter)
    })
    .await
    .map_err(|error| format!("Bible chapter index task failed: {error}"))?
}

#[tauri::command]
pub async fn get_bible_passage(
    sidecar: State<'_, SidecarClient>,
    translation_id: String,
    reference: String,
) -> Result<LocalPassage, String> {
    let sidecar = sidecar.inner().clone();
    tauri::async_runtime::spawn_blocking(move || sidecar.passage(translation_id, reference))
        .await
        .map_err(|error| format!("Bible passage lookup task failed: {error}"))?
}
