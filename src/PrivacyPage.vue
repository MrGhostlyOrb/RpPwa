<script setup lang="ts">
import TextCard from './components/TextCard.vue'
import privacyHTML from '../public/privacy-policy.html?raw'
import FooterCard from './components/FooterCard.vue'
import TopHeader from './components/TopHeader.vue'
</script>

<template>
  <TopHeader />
  <br />
  <main>
    <TextCard title="Privacy" :body="privacyHTML" />
    <FooterCard />
  </main>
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
