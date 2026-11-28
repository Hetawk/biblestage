<template>
  <section id="getting-started" class="scroll-mt-28" aria-labelledby="getting-started-title">
    <p class="text-xs font-bold uppercase tracking-[0.16em] text-gold-dark">01 · First steps</p>
    <h2 id="getting-started-title" class="mt-3 font-display text-3xl leading-tight sm:text-4xl">
      Open and find a passage
    </h2>
    <p class="mt-4 max-w-3xl text-base leading-7 text-muted">
      The desktop app opens on the Bible reader. Passage lookup uses the connected BibleStage API; installed offline Bible packages can be used without a network connection.
    </p>

    <ol class="mt-7 grid gap-4 sm:grid-cols-2">
      <li class="rounded-xl border border-border bg-white/60 p-5">
        <span class="font-mono text-xs font-bold text-gold-dark">01</span>
        <h3 class="mt-3 font-semibold">Choose a translation</h3>
        <p class="mt-2 text-base leading-7 text-muted">
          KJV is selected by default. Choose another available English translation from the list when needed.
        </p>
      </li>
      <li class="rounded-xl border border-border bg-white/60 p-5">
        <span class="font-mono text-xs font-bold text-gold-dark">02</span>
        <h3 class="mt-3 font-semibold">Enter a reference</h3>
        <p class="mt-2 text-base leading-7 text-muted">
          Use USFM notation, for example <code class="font-mono text-gold-dark">JHN.3.16</code> or
          <code class="font-mono text-gold-dark">1CO.13.4-7</code>.
        </p>
      </li>
      <li class="rounded-xl border border-border bg-white/60 p-5">
        <span class="font-mono text-xs font-bold text-gold-dark">03</span>
        <h3 class="mt-3 font-semibold">Open the passage</h3>
        <p class="mt-2 text-base leading-7 text-muted">
          Choosing a verse from the selectors opens it automatically. For typed references, select <strong>Open passage</strong> or press Enter.
        </p>
      </li>
      <li class="rounded-xl border border-border bg-white/60 p-5">
        <span class="font-mono text-xs font-bold text-gold-dark">04</span>
        <h3 class="mt-3 font-semibold">Check the connection</h3>
        <p class="mt-2 text-base leading-7 text-muted">
          The status indicator reports API availability. Online lookup needs a connection; installed offline editions remain available in the desktop app.
        </p>
      </li>
    </ol>
  </section>
</template>
