<script setup lang="ts">
import { dateRange, placeOf, type Education } from '~/types'

defineProps<{ educations: Education[] }>()

function subtitle(school: Education): string {
  const degree = [school.major_degree, school.minor_degree].filter(Boolean).join(' and ')
  return [degree, placeOf(school)].filter(Boolean).join(' — ')
}
</script>

<template>
  <section>
    <h2>Education</h2>
    <div v-for="school in educations" :key="school.id" class="entry">
      <div class="row">
        <span class="org">{{ school.name }}</span>
        <span class="dates">{{ dateRange(school) }}</span>
      </div>
      <div v-if="subtitle(school)" class="place">{{ subtitle(school) }}</div>
      <ul v-if="school.highlights.length">
        <li v-for="item in school.highlights" :key="item.id">{{ item.content }}</li>
      </ul>
    </div>
  </section>
</template>
