<script setup lang="ts">
import type { Education, Employer, Highlight, Skill, Subject } from '~/types'

interface Paginated<T> { items: T[] }
interface LoginResponse { access_token: string, expires_in: number }

const config = useRuntimeConfig()
const base = config.apiBaseUrl as string
const subjectId = config.subjectId as string

// Runs on the server during SSR: the demo credentials never reach the browser.
const login = await $fetch<LoginResponse>(`${base}/auth/login`, {
  method: 'POST',
  body: { email: config.demoEmail, password: config.demoPassword },
})
const headers = { Authorization: `Bearer ${login.access_token}` }
const list = <T>(path: string) => $fetch<Paginated<T>>(`${base}${path}`, { headers })

const subject = await $fetch<Subject>(`${base}/subjects/${subjectId}`, { headers })
const [skills, highlights, employers, educations] = await Promise.all([
  list<Skill>(`/subjects/${subjectId}/skills?per_page=100`),
  list<Highlight>(`/subjects/${subjectId}/highlights?per_page=100`),
  list<Employer>(`/subjects/${subjectId}/employers?per_page=100`),
  list<Education>(`/subjects/${subjectId}/educations?per_page=100`),
])

for (const employer of employers.items) {
  employer.highlights = (await list<Highlight>(`/subjects/${subjectId}/employers/${employer.id}/highlights?per_page=100`)).items
}
for (const education of educations.items) {
  education.highlights = (await list<Highlight>(`/subjects/${subjectId}/educations/${education.id}/highlights?per_page=100`)).items
}

const fullName = [subject.first_name, subject.last_name].filter(Boolean).join(' ')
useSeoMeta({ title: `${fullName} — Résumé` })
</script>

<template>
  <main>
    <ResumeHeader :subject="subject" />
    <section v-if="subject.overview">
      <h2>Summary</h2>
      <p>{{ subject.overview }}</p>
    </section>
    <ExperienceList v-if="employers.items.length" :employers="employers.items" />
    <SkillChips v-if="skills.items.length" :skills="skills.items" />
    <section v-if="highlights.items.length">
      <h2>Highlights</h2>
      <ul>
        <li v-for="item in highlights.items" :key="item.id">{{ item.content }}</li>
      </ul>
    </section>
    <EducationList v-if="educations.items.length" :educations="educations.items" />
    <footer>Rendered server-side from the Resume Builder API.</footer>
  </main>
</template>
