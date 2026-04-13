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
    <TextCard action-location="center" title="Privacy" :body="privacyHTML" />
    <FooterCard />
  </main>
</template>
