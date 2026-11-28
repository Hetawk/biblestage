<script setup lang="ts">
withDefaults(
  defineProps<{
    id: string;
    label: string;
    min?: number;
    max?: number;
  }>(),
  {
    min: 16,
    max: 40,
  },
);

const fontSize = defineModel<number>({ required: true });
</script>

<template>
  <div class="min-w-36">
    <div class="mb-1 flex items-center justify-between gap-2">
      <label class="text-[10px] font-medium text-subtle" :for="id">{{ label }}</label>
      <output class="font-mono text-[10px] tabular-nums text-gold-light" :for="id">
        {{ fontSize }} px
      </output>
    </div>
    <input
      :id="id"
      v-model.number="fontSize"
      class="h-2 w-full cursor-pointer accent-gold"
      type="range"
      :min="min"
      :max="max"
      step="1"
    />
  </div>
</template>
