package bible

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"sort"
	"strings"

	"biblestage/backend/internal/publicdomain"
)

type Source interface {
	ListTranslations(context.Context, string) (json.RawMessage, error)
	GetPassage(context.Context, string, string) (json.RawMessage, error)
	ListChapterVerses(context.Context, string, string, int) ([]int, error)
}

type IndexSource interface {
	GetIndex(context.Context, string) (json.RawMessage, error)
}

type Provider struct {
	youVersion   Source
	publicDomain Source
}

func NewProvider(youVersion, publicDomain Source) *Provider {
	return &Provider{youVersion: youVersion, publicDomain: publicDomain}
}

func (p *Provider) ListTranslations(ctx context.Context, language string) (json.RawMessage, error) {
	supplemental, err := p.publicDomain.ListTranslations(ctx, language)
	if err != nil {
		return nil, err
	}

	online, err := p.youVersion.ListTranslations(ctx, language)
	if err != nil {
		if isEnglish(language) {
			slog.Warn("YouVersion translations unavailable; returning public-domain translations", "error", err.Error())
			return supplemental, nil
		}
		return nil, err
	}

	var supplementalList []json.RawMessage
	if err := json.Unmarshal(supplemental, &supplementalList); err != nil {
		return nil, errors.New("public-domain provider returned an invalid translation list")
	}
	var onlineList []json.RawMessage
	if err := json.Unmarshal(online, &onlineList); err != nil {
		return nil, errors.New("YouVersion returned an invalid translation list")
	}
	for _, translation := range onlineList {
		if translationID(translation) != publicdomain.KJVTranslationID {
			supplementalList = append(supplementalList, translation)
		}
	}
	if isEnglish(language) {
		sort.SliceStable(supplementalList, func(i, j int) bool {
			return translationRank(supplementalList[i]) < translationRank(supplementalList[j])
		})
	}
	return json.Marshal(supplementalList)
}

func (p *Provider) GetPassage(ctx context.Context, translationID, reference string) (json.RawMessage, error) {
	if translationID == publicdomain.KJVTranslationID {
		return p.publicDomain.GetPassage(ctx, translationID, reference)
	}
	return p.youVersion.GetPassage(ctx, translationID, reference)
}

func (p *Provider) GetIndex(ctx context.Context, translationID string) (json.RawMessage, error) {
	if translationID == publicdomain.KJVTranslationID {
		return nil, errors.New("public-domain Bible index is provided by the desktop reader")
	}
	indexSource, ok := p.youVersion.(IndexSource)
	if !ok {
		return nil, errors.New("Bible provider does not expose a content index")
	}
	return indexSource.GetIndex(ctx, translationID)
}

func (p *Provider) ListChapterVerses(ctx context.Context, translationID, book string, chapter int) ([]int, error) {
	if translationID == publicdomain.KJVTranslationID {
		return p.publicDomain.ListChapterVerses(ctx, translationID, book, chapter)
	}
	return p.youVersion.ListChapterVerses(ctx, translationID, book, chapter)
}

func isEnglish(language string) bool {
	language = strings.ToLower(language)
	return language == "en" || strings.HasPrefix(language, "en-")
}

func translationID(translation json.RawMessage) string {
	var item struct {
		ID json.RawMessage `json:"id"`
	}
	if err := json.Unmarshal(translation, &item); err != nil {
		return ""
	}
	var id string
	if err := json.Unmarshal(item.ID, &id); err == nil {
		return id
	}
	return string(item.ID)
}

var preferredEnglishOrder = map[string]int{
	"KJV": 0,
	"ESV": 1,
	"NIV": 2,
	"NLT": 3,
	"BSB": 4,
}

func translationRank(translation json.RawMessage) int {
	var item struct {
		ID                json.RawMessage `json:"id"`
		Abbreviation      string          `json:"abbreviation"`
		LocalAbbreviation string          `json:"local_abbreviation"`
		Title             string          `json:"title"`
		LocalTitle        string          `json:"local_title"`
	}
	if err := json.Unmarshal(translation, &item); err != nil {
		return len(preferredEnglishOrder) + 1
	}

	for _, identifier := range []string{
		item.LocalAbbreviation,
		item.Abbreviation,
		translationID(translation),
	} {
		if rank, ok := preferredEnglishOrder[strings.ToUpper(strings.TrimSpace(identifier))]; ok {
			return rank
		}
	}

	title := strings.ToLower(item.LocalTitle + " " + item.Title)
	for _, preferredTitle := range []struct {
		abbreviation string
		name         string
	}{
		{abbreviation: "KJV", name: "king james version"},
		{abbreviation: "ESV", name: "english standard version"},
		{abbreviation: "NIV", name: "new international version"},
		{abbreviation: "NLT", name: "new living translation"},
		{abbreviation: "BSB", name: "berean standard bible"},
	} {
		if strings.Contains(title, preferredTitle.name) {
			return preferredEnglishOrder[preferredTitle.abbreviation]
		}
	}
	return len(preferredEnglishOrder) + 1
}
