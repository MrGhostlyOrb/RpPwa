<script setup lang="ts">
import FooterCard from './components/FooterCard.vue'
import TopHeader from './components/TopHeader.vue'
import HeroCarousel from './components/HeroCarousel.vue';
import { ref } from 'vue';
import type { ActionItem } from './components/UserAction.vue';
import TopNavigation from './components/TopNavigation.vue';
import VarCard from './components/VarCard.vue';

const contactUsButton: ActionItem = {
  type: 'link',
  text: `Contact Us`,
  URL: `/contact`,
  icon: ref('phone'),
  style: "button",
}
</script>

<template>
  <TopHeader />
  <TopNavigation/>
  <br />
  <main>
    <HeroCarousel :title="'Contact Us'" :sub-title="'For All Your Packaging Needs'" :actions="[contactUsButton]" :images="['']" :body="''"/>
    <VarCard :rounded="true" :padding="true" title="Cant find what you're looking for? Contact Richmond Today!" :action-location="'center'" class="purple-background center"/>
    <VarCard :rounded="true" :padding="true" title="Directions to our warehouse in Liverpool" :action-location="'center'" class="green-background center"/>
    <FooterCard />
  </main>
</template>
