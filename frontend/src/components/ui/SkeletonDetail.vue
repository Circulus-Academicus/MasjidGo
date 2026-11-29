<template>
  <div role="status" aria-live="polite">
    <span class="sr-only">Memuat data…</span>

    <div class="grid gap-5 lg:grid-cols-3 lg:items-start" aria-hidden="true">
      <div class="space-y-5 lg:col-span-2">
        <div class="card overflow-hidden">
          <div class="h-56 w-full animate-pulse bg-border/60 motion-reduce:animate-none sm:h-72" />
          <div class="space-y-3 p-5 sm:p-6">
            <div class="h-6 w-2/3 animate-pulse rounded bg-border/60 motion-reduce:animate-none" />
            <div class="h-3 w-1/3 animate-pulse rounded bg-border/60 motion-reduce:animate-none" />
            <div class="h-3 w-full animate-pulse rounded bg-border/40 motion-reduce:animate-none" />
            <div class="h-3 w-5/6 animate-pulse rounded bg-border/40 motion-reduce:animate-none" />
          </div>
        </div>
      </div>

      <div class="card space-y-3 p-5">
        <div class="h-4 w-1/2 animate-pulse rounded bg-border/60 motion-reduce:animate-none" />
        <div class="h-8 w-3/4 animate-pulse rounded bg-border/60 motion-reduce:animate-none" />
        <div class="h-2 w-full animate-pulse rounded-full bg-border/40 motion-reduce:animate-none" />
        <div class="h-11 w-full animate-pulse rounded-lg bg-border/60 motion-reduce:animate-none" />
      </div>
    </div>
  </div>
</template>
