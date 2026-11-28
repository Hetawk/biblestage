<template>
  <section id="keyboard" class="scroll-mt-28 border-t border-border pt-10" aria-labelledby="keyboard-title">
    <p class="text-xs font-bold uppercase tracking-[0.16em] text-gold-dark">04 · Keyboard use</p>
    <h2 id="keyboard-title" class="mt-3 font-display text-3xl leading-tight sm:text-4xl">
      Keyboard shortcuts
    </h2>
    <p class="mt-4 max-w-3xl text-base leading-7 text-muted">
      Navigate scripture from the reader workspace. Arrow-key navigation does not interfere with typing in form fields or operating the passage selectors.
    </p>

    <div class="mt-6 overflow-hidden rounded-xl border border-border bg-white/60">
      <div class="overflow-x-auto">
        <table class="w-full min-w-[42rem] border-collapse text-left text-base leading-7">
          <thead class="bg-paper-deep text-sm uppercase tracking-wide text-muted">
            <tr>
              <th scope="col" class="px-4 py-3 font-semibold">Key</th>
              <th scope="col" class="px-4 py-3 font-semibold">Action</th>
              <th scope="col" class="px-4 py-3 font-semibold">Availability</th>
            </tr>
          </thead>
          <tbody>
            <tr class="border-t border-border">
              <td class="px-4 py-3 font-mono">Enter</td>
              <td class="px-4 py-3">Submit the passage reference while the reference field is focused.</td>
              <td class="px-4 py-3">Available</td>
            </tr>
            <tr class="border-t border-border">
              <td class="px-4 py-3 font-mono">Left / Up · Right / Down</td>
              <td class="px-4 py-3">Show the previous or next verse; navigation continues across chapter and book boundaries.</td>
              <td class="px-4 py-3">Bible reader workspace</td>
            </tr>
            <tr class="border-t border-border">
              <td class="px-4 py-3 font-mono">Tab / Shift+Tab</td>
              <td class="px-4 py-3">Move focus between interactive controls.</td>
              <td class="px-4 py-3">Standard browser/OS behavior</td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>

    <p class="mt-4 text-base leading-7 text-muted">
      The Book and Chapter arrow groups move to the first verse in the adjacent book or chapter. Verse arrows and the arrow keys move one verse at a time. Use Project to open the separate audience display; it follows passage, background, and text-size changes immediately.
    </p>
  </section>
</template>
