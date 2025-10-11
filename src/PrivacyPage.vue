<script setup lang="ts">
import TextCard from './components/TextCard.vue'
import privacyHTML from '../public/privacy-policy.html?raw'
import FooterCard from './components/FooterCard.vue'
import DialogPopup from './components/CookiePopup.vue'

const env = window.__ENV__ || {}
console.log(env)

declare global {
  interface Window {
    __ENV__?: {
      CDN_URL?: string
    }
  }
}
</script>

<template>
  <header style="min-height: 60px">
    <section
      onclick="location.href='/'"
      class=""
      style="display: flex; gap: 5px; margin-left: 15px"
    >
      <span class="material-icons heading"> attach_file </span>
      <a href="/" class="heading">Richmond Paper Supply</a>
    </section>
  </header>
  <br />
  <main>
    <TextCard title="Privacy" :body="privacyHTML" />
    <FooterCard />
  </main>
  <DialogPopup />
</template>

<style scoped>
header {
  line-height: 1.5;
}

.logo {
  display: block;
  margin: 0 auto 2rem;
}

@media (min-width: 1024px) {
  header {
    display: flex;
    place-items: center;
    padding-right: calc(var(--section-gap) / 2);
  }

  .logo {
    margin: 0 2rem 0 0;
  }

  header .wrapper {
    display: flex;
    place-items: flex-start;
    flex-wrap: wrap;
  }
}
</style>
