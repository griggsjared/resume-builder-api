// https://nuxt.com/docs/api/configuration/nuxt-config
export default defineNuxtConfig({
  compatibilityDate: '2025-07-15',
  devtools: { enabled: true },
  css: ['~/assets/main.css'],
  runtimeConfig: {
    // Server-only (not exposed to the client); override with NUXT_API_BASE_URL,
    // NUXT_DEMO_EMAIL, NUXT_DEMO_PASSWORD, NUXT_SUBJECT_ID at runtime.
    apiBaseUrl: 'https://resume-builder-api.jaredgriggs.dev',
    demoEmail: 'demo@example.com',
    demoPassword: 'DemoPass2026!x9',
    subjectId: '01a296d6-7aa8-762d-896a-1a16bd74e0e7',
  },
})
