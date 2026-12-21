<script setup lang="ts">
import type { Skill } from '~/types'

defineProps<{ skills: Skill[] }>()
</script>

<template>
  <section>
    <h2>Skills</h2>
    <div class="chips">
      <span v-for="skill in skills" :key="skill.id" class="chip">
        {{ skill.name }}<small v-if="skill.category"> · {{ skill.category }}</small>
      </span>
    </div>
  </section>
</template>
