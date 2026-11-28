<template>
  <section id="bible-reader" class="scroll-mt-28 border-t border-border pt-10" aria-labelledby="bible-reader-title">
    <p class="text-xs font-bold uppercase tracking-[0.16em] text-gold-dark">02 · Reader and projection</p>
    <h2 id="bible-reader-title" class="mt-3 font-display text-3xl leading-tight sm:text-4xl">
      Prepare and project a passage
    </h2>

    <div class="mt-6 grid gap-6 md:grid-cols-2">
      <article class="rounded-xl border border-border bg-white/60 p-5">
        <h3 class="font-semibold">Browse or search for a passage</h3>
        <ol class="mt-3 list-decimal space-y-2 pl-5 text-base leading-7 text-muted">
          <li>Choose a book, chapter, and verse from the selectors; choosing a verse opens it automatically.</li>
          <li>Or enter a USFM reference such as <code>JHN.3.16-18</code>.</li>
          <li>Select a translation and choose <strong>Open passage</strong>.</li>
          <li>After opening a passage, use the translation dropdown beside its reference to switch editions without returning to the lookup form.</li>
        </ol>
        <p class="mt-3 text-sm leading-6 text-muted">
          Book and chapter choices follow the selected edition; verse numbers load from that chapter's index. References unavailable in that edition are reported instead of silently switching to another version.
        </p>
      </article>
      <article class="rounded-xl border border-border bg-white/60 p-5">
        <h3 class="font-semibold">Compare languages</h3>
        <ol class="mt-3 list-decimal space-y-2 pl-5 text-base leading-7 text-muted">
          <li>Expand <strong>Add a second language</strong>.</li>
          <li>Choose a language and an available translation.</li>
          <li>Open a passage; the preview places both translations on the same screen.</li>
        </ol>
        <p class="mt-3 text-sm leading-6 text-muted">
          Available translations depend on provider access and each edition's terms.
        </p>
      </article>
      <article class="rounded-xl border border-border bg-white/60 p-5">
        <h3 class="font-semibold">Prepare the display</h3>
        <ul class="mt-3 list-disc space-y-2 pl-5 text-base leading-7 text-muted">
          <li>Filter the background library to original artwork, photos, or gradients, then choose a local background.</li>
          <li>Use the text-size slider to adjust reading and projection text.</li>
          <li>Use the Book and Chapter arrow groups to move to another book or chapter; Verse arrows move one verse at a time.</li>
          <li>Use <strong>Clear</strong> to remove the current passage.</li>
          <li>Choose <strong>Focus</strong> to hide navigation; use <strong>Exit focus</strong> or Escape to return.</li>
        </ul>
        <p class="mt-3 text-sm leading-6 text-muted">
          Background files are bundled with the app and do not require an image API or internet connection.
        </p>
      </article>
    </div>

    <aside class="mt-6 rounded-xl border border-gold/30 bg-gold/10 p-5" role="note">
      <h3 class="font-semibold text-ink">Project to a separate window</h3>
      <p class="mt-2 text-base leading-7 text-muted">
        Open a passage and select <strong>Project</strong> to show the scripture with a small passage reference at the top of a separate audience window. Reader controls stay in the workspace, while passage navigation, background changes, and text-size adjustments update the projection immediately.
      </p>
    </aside>
  </section>
</template>
