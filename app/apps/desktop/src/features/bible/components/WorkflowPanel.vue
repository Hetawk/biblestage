<template>
  <section class="rounded-xl border border-white/10 bg-surface p-4 sm:p-5">
    <div class="flex items-center gap-3">
      <span class="grid size-8 place-items-center rounded-lg border border-gold/25 bg-gold/10 text-sm text-gold-light" aria-hidden="true">
        ✳
      </span>
      <div>
        <p class="font-mono text-[8px] uppercase tracking-[0.16em] text-gold-light">Workflow</p>
        <h2 class="mt-0.5 font-display text-base font-medium">Preview before live</h2>
      </div>
    </div>
    <p class="mt-3 text-[11px] leading-5 text-subtle">
      Passages are fetched for preparation. Nothing is sent to an audience display from this reader.
    </p>

    <ol class="mt-4 border-t border-white/10">
      <li class="flex min-h-11 items-center gap-2.5 border-b border-white/10">
        <span class="grid size-5 place-items-center rounded-full border border-gold text-[9px] font-mono text-gold-light">1</span>
        <span class="flex-1 text-[10px] font-semibold text-subtle">Find scripture</span>
        <span class="text-[10px] text-green" aria-label="Current step">✓</span>
      </li>
      <li class="flex min-h-11 items-center gap-2.5 border-b border-white/10">
        <span class="grid size-5 place-items-center rounded-full border border-white/15 text-[9px] font-mono text-muted">2</span>
        <span class="text-[10px] font-semibold text-subtle">Prepare preview</span>
        <span class="ml-auto text-[9px] text-muted">Studio</span>
      </li>
      <li class="flex min-h-11 items-center gap-2.5">
        <span class="grid size-5 place-items-center rounded-full border border-white/15 text-[9px] font-mono text-muted">3</span>
        <span class="text-[10px] font-semibold text-subtle">Send live</span>
        <span class="ml-auto text-[9px] text-muted">Operator-controlled</span>
      </li>
    </ol>
  </section>

  <section class="rounded-xl border border-gold/20 bg-gold/5 p-4">
    <div class="flex items-center gap-2 font-mono text-[8px] uppercase tracking-[0.13em] text-gold-light">
      <span class="grid size-6 place-items-center rounded-md border border-gold/20" aria-hidden="true">⌑</span>
      Provider connection
    </div>
    <p class="mt-3 text-[10px] leading-5 text-subtle">
      YouVersion access is handled by the server. Your app key is never sent to this screen.
    </p>
    <div class="mt-3 flex justify-between border-t border-white/10 pt-2.5 font-mono text-[8px] text-muted">
      <span>YouVersion Platform API</span>
      <span>HTTPS</span>
    </div>
  </section>
</template>
