<script setup lang="ts">
import { dateRange, placeOf, type Employer } from '~/types'

defineProps<{ employers: Employer[] }>()
</script>

<template>
  <section>
    <h2>Experience</h2>
    <div v-for="job in employers" :key="job.id" class="entry">
      <div class="row">
        <span class="org">{{ job.name }}</span>
        <span class="dates">{{ dateRange(job) }}</span>
      </div>
      <div v-if="placeOf(job)" class="place">{{ placeOf(job) }}</div>
      <ul v-if="job.highlights.length">
        <li v-for="item in job.highlights" :key="item.id">{{ item.content }}</li>
      </ul>
    </div>
  </section>
</template>
