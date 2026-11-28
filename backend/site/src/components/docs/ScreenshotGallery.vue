<script setup lang="ts">
const steps = [
  {
    id: "workflow-select",
    label: "Select a passage",
    title: "Choose a verse or enter a reference",
    description:
      "Choose the book, chapter, and verse to load it immediately. For a passage range, type a USFM reference such as JHN.3.16-18, choose a translation, then select Open passage or press Enter.",
    src: "/docs/screenshots/passage-selection.png",
    alt: "Passage lookup with John chapter 3 verse 16 selected, the KJV translation, and the reference field.",
    caption: "Choose a verse from the selectors or submit a typed reference.",
    width: 1748,
    height: 546,
  },
  {
    id: "workflow-prepare",
    label: "Prepare the slide",
    title: "Set the background and reading size",
    description:
      "Choose a locally bundled background and adjust the slide text-size slider. The preview updates in the workspace; when projection is active, these changes are sent to the audience display too.",
    src: "/docs/screenshots/appearance-controls.png",
    alt: "Workspace preview of John 3:16 with the Deep ocean background selected and slide text-size controls.",
    caption: "Preview the selected background and adjust text before or during projection.",
    width: 1832,
    height: 1132,
  },
  {
    id: "workflow-project",
    label: "Project",
    title: "Open the clean audience display",
    description:
      "Select Project in the reader workspace to open a separate window. The audience sees the scripture and background, with a small passage reference at the top; reader controls stay in the operator workspace. Use Full screen when you are ready to fill the display.",
    src: "/docs/screenshots/audience-projection.png",
    alt: "The audience projection displays John 3:16 in large white type with a small John 3:16 reference at the top, without reader controls.",
    caption: "The separate audience window shows scripture and its reference, without workspace controls.",
    width: 2984,
    height: 1530,
  },
  {
    id: "workflow-navigate",
    label: "Navigate live",
    title: "Move through verses from the workspace",
    description:
      "Use the Book, Chapter, or Verse arrow groups to navigate at the level you need. Book and Chapter controls open at the first verse; Verse controls and Left/Up or Right/Down keys move one verse at a time. The projected passage updates immediately.",
    src: "/docs/screenshots/reader-controls-live.png",
    alt: "Reader controls during projection, showing previous and next book, chapter, and verse buttons, a translation selector, text-size control, and the active live-projection status.",
    caption: "Switch translations or navigate book, chapter, and verse from the operator workspace.",
    width: 1832,
    height: 1552,
  },
];
</script>

<template>
  <section id="screenshots" class="scroll-mt-28 border-t border-border pt-10" aria-labelledby="screenshots-title">
    <p class="text-xs font-bold uppercase tracking-[0.16em] text-gold-dark">03 · Step-by-step workflow</p>
    <h2 id="screenshots-title" class="mt-3 font-display text-3xl leading-tight sm:text-4xl">
      From passage selection to projection
    </h2>
    <p class="mt-4 max-w-3xl text-base leading-7 text-muted">
      Follow the numbered steps to prepare and present a passage. Use the step links or Previous and Next controls to move through the guide; each screenshot shows the current BibleStage desktop preview.
    </p>

    <nav class="mt-6" aria-label="Walkthrough steps">
      <ol class="grid grid-cols-2 gap-2 sm:grid-cols-4">
        <li v-for="(step, index) in steps" :key="step.id">
          <a
            class="flex h-full items-center gap-2 rounded-lg border border-border bg-white/60 px-3 py-3 text-sm font-medium leading-5 text-muted transition hover:border-gold/50 hover:bg-gold/10 hover:text-ink focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-gold-dark"
            :href="`#${step.id}`"
            :aria-label="`Step ${index + 1}: ${step.label}`"
          >
            <span class="font-mono text-xs font-bold text-gold-dark">0{{ index + 1 }}</span>
            <span>{{ step.label }}</span>
          </a>
        </li>
      </ol>
    </nav>

    <div class="mt-6 space-y-5">
      <article
        v-for="(step, index) in steps"
        :id="step.id"
        :key="step.id"
        class="scroll-mt-28 overflow-hidden rounded-xl border border-border bg-white/60"
      >
        <div class="grid min-w-0 md:grid-cols-[minmax(0,0.82fr)_minmax(0,1.18fr)]">
          <div class="flex min-w-0 flex-col p-5 sm:p-7">
            <p class="font-mono text-xs font-bold uppercase tracking-[0.14em] text-gold-dark">
              Step 0{{ index + 1 }} of 04
            </p>
            <h3 class="mt-3 font-display text-2xl leading-tight text-ink sm:text-3xl">
              {{ step.title }}
            </h3>
            <p class="mt-4 text-base leading-7 text-muted">
              {{ step.description }}
            </p>
            <nav class="mt-6 flex items-center justify-between gap-3 border-t border-border pt-4" :aria-label="`Step ${index + 1} navigation`">
              <a
                v-if="index > 0"
                class="text-sm font-semibold text-gold-dark underline underline-offset-4 hover:text-ink focus-visible:outline-2 focus-visible:outline-gold-dark"
                :href="`#${steps[index - 1]?.id}`"
              >
                ← Previous
              </a>
              <span v-else />
              <a
                v-if="index < steps.length - 1"
                class="text-right text-sm font-semibold text-gold-dark underline underline-offset-4 hover:text-ink focus-visible:outline-2 focus-visible:outline-gold-dark"
                :href="`#${steps[index + 1]?.id}`"
              >
                Next: {{ steps[index + 1]?.label }} →
              </a>
              <a
                v-else
                class="text-right text-sm font-semibold text-gold-dark underline underline-offset-4 hover:text-ink focus-visible:outline-2 focus-visible:outline-gold-dark"
                href="#keyboard"
              >
                Continue to keyboard shortcuts →
              </a>
            </nav>
          </div>

          <figure class="flex min-w-0 flex-col justify-center border-t border-border bg-paper-deep md:border-l md:border-t-0">
            <img
              class="block h-auto max-h-[34rem] w-full object-contain"
              :src="step.src"
              :alt="step.alt"
              loading="lazy"
              :width="step.width"
              :height="step.height"
            />
            <figcaption class="border-t border-border px-4 py-3 text-sm leading-6 text-muted sm:px-5">
              {{ step.caption }}
            </figcaption>
          </figure>
        </div>
      </article>
    </div>
  </section>
</template>
