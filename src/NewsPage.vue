<script setup lang="ts">
import FooterCard from './components/FooterCard.vue'
import TopHeader from './components/TopHeader.vue'
import HeroCarousel from './components/HeroCarousel.vue';
import TopNavigation from './components/TopNavigation.vue';
import { ref } from 'vue';
import type { ActionItem } from './components/UserAction.vue';
import ImageCard from './components/ImageCard.vue';

const contactUsButton: ActionItem = {
  type: 'link',
  text: `Contact Us`,
  URL: `/contact`,
  icon: ref('phone'),
  style: "button",
}

const placeAnOrderButton: ActionItem = {
  type: 'link',
  text: `Place An Order`,
  URL: `/my-account/orders`,
  icon: ref('phone'),
  style: "button",
}

const env = window.__ENV__ || {}
console.log(env)
</script>

<template>
  <TopHeader />
  <TopNavigation />
  <br />
  <main>
    <HeroCarousel 
      :images="['x.png']" 
      title="Latest News" 
      :subTitle="'A Family Run Business Since 1936'" 
      body="Stay up to date with everything happening at Richmond Paper Supply. Here, we share updates on new products, industry insights, sustainability initiatives, and behind‑the‑scenes developments shaping the future of our business.<br>Whether you’re a long‑standing customer or discovering us for the first time, this is the place to explore what’s new, what’s changing, and how we continue to support UK businesses with dependable, high‑quality paper and packaging solutions." 
      :actions="[contactUsButton, placeAnOrderButton]"
    />
    <div style="display: flex; gap: 16px;">
      <ImageCard 
        :sources="[{
          source: '',
          alternativeText: '',
          text: '',
          link: ''
        }]"
        :title="'Burger Boxes for Takeaway: Eco, Versatile Options for Your Whole Menu'"
        action-location="left"
      />
      <ImageCard
        :sources="[{
          source: '',
          alternativeText: '',
          text: '',
          link: ''
        }]"
        :title="'Practical Swaps to Eco-Friendly Takeaway Packaging (Your Simple Guide)'"
        action-location="left"
      />
    </div>
    <FooterCard />
  </main>
</template>
