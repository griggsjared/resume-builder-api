<script lang="ts">
// Module scope on the server: persists across SSR requests in one process,
// so the demo token is reused until shortly before it expires.
let cachedToken: { value: string, expiresAt: number } | undefined
</script>

<script setup lang="ts">
import type { Education, Employer, Highlight, Skill, Subject } from '~/types'

interface Paginated<T> { items: T[] }
interface LoginResponse { access_token: string, expires_in: number }
interface ResumeData {
  subject: Subject
  skills: Skill[]
  highlights: Highlight[]
  employers: Employer[]
  educations: Education[]
}

// Runs once on the server during SSR; useAsyncData ships the result to the
// client as payload, so the browser never re-runs the fetcher (where the
// server-only credentials would be undefined).
const { data } = await useAsyncData<ResumeData>('resume', async () => {
  const config = useRuntimeConfig()
  const base = config.apiBaseUrl as string
  const subjectId = config.subjectId as string
  const $api = useRequestFetch()

  if (!cachedToken || cachedToken.expiresAt <= Date.now() + 60_000) {
    const login = await $api<LoginResponse>(`${base}/auth/login`, {
      method: 'POST',
      body: { email: config.demoEmail, password: config.demoPassword },
    })
    cachedToken = { value: login.access_token, expiresAt: Date.now() + (login.expires_in ?? 3600) * 1000 }
  }
  const headers = { Authorization: `Bearer ${cachedToken.value}` }
  const list = <T>(path: string) => $api<Paginated<T>>(`${base}${path}`, { headers })

  const subject = await $api<Subject>(`${base}/subjects/${subjectId}`, { headers })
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

  return {
    subject,
    skills: skills.items,
    highlights: highlights.items,
    employers: employers.items,
    educations: educations.items,
  }
})

const subject = data.value!.subject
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
    <ExperienceList v-if="data!.employers.length" :employers="data!.employers" />
    <SkillChips v-if="data!.skills.length" :skills="data!.skills" />
    <section v-if="data!.highlights.length">
      <h2>Highlights</h2>
      <ul>
        <li v-for="item in data!.highlights" :key="item.id">{{ item.content }}</li>
      </ul>
    </section>
    <EducationList v-if="data!.educations.length" :educations="data!.educations" />
    <footer>Rendered server-side from the Resume Builder API.</footer>
  </main>
</template>
