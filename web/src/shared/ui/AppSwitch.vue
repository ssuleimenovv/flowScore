<script setup lang="ts">
// The iOS switch: 51 by 31, the knob 27. Its name comes from the label around it
const on = defineModel<boolean>({ required: true })
</script>

<template>
  <input v-model="on" class="switch" type="checkbox" role="switch" />
</template>

<style scoped>
.switch {
  position: relative;
  flex-shrink: 0;
  width: 51px;
  height: 31px;
  border-radius: var(--fs-radius-full);
  background: var(--fs-fill);
  appearance: none;
  cursor: pointer;
  transition: background-color var(--fs-duration-toggle) var(--fs-ease-switch);
}

.switch::after {
  position: absolute;
  top: 2px;
  left: 2px;
  width: 27px;
  height: 27px;
  border-radius: 50%;
  background: #fff;
  box-shadow: 0 2px 6px rgba(0, 0, 0, 0.25);
  content: '';
  transition: transform var(--fs-duration-toggle) var(--fs-ease-switch);
}

.switch:checked {
  background: var(--fs-accent);
}

.switch:checked::after {
  transform: translateX(20px);
}
</style>
