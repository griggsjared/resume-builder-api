<script setup lang="ts">
import { placeOf, type Subject } from '~/types'

const { subject } = defineProps<{ subject: Subject }>()

const fullName = [subject.first_name, subject.last_name].filter(Boolean).join(' ')
const contact = [subject.email, subject.phone_number, placeOf(subject)].filter(Boolean)
</script>

<template>
  <header>
    <h1>{{ fullName }}</h1>
    <div v-if="subject.title" class="title">{{ subject.title }}</div>
    <div v-if="contact.length" class="contact">
      <template v-for="(part, i) in contact" :key="i">
        <span v-if="i > 0" class="sep">·</span><span>{{ part }}</span>
      </template>
    </div>
  </header>
</template>
