<script setup lang="ts">
defineProps<{title:string;wide?:boolean}>()
const emit=defineEmits<{close:[]}>()
</script>
<template>
  <div class="modal-backdrop" @click.self="emit('close')">
    <section class="modal" :class="{wide}">
      <header><h3>{{ title }}</h3><button class="icon-btn" @click="emit('close')">×</button></header>
      <div class="modal-body"><slot /></div>
      <footer v-if="$slots.footer"><slot name="footer" /></footer>
    </section>
  </div>
</template>
