<script setup lang="ts">
import TextCard from './components/TextCard.vue'
import FooterCard from './components/FooterCard.vue'
import TopHeader from './components/TopHeader.vue'
import HeroCarousel from './components/HeroCarousel.vue';
import TopNavigation from './components/TopNavigation.vue';
import { ref } from 'vue';
import type { ActionItem } from './components/UserAction.vue';
import ImageCard from './components/ImageCard.vue';
import InformationAccordion from './components/InformationAccordion.vue';

const contactUsButton: ActionItem = {
  type: 'link',
  text: `Contact Us`,
  URL: `/contact`,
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
      title="Sustainable & Eco-Friendly Food Packaging" 
      :subTitle="'Supplying takeaway packaging and catering disposables for over 75 years!'" 
      body="Richmond Paper Supply Company is a trusted eco friendly food packaging supplier. Our sustainable food packaging solutions balance performance with responsible sourcing, including kraft paper boxes for food, compostable coffee cups, paper straws for catering, and biodegradable packaging options." 
      :actions="[contactUsButton]"
    />
    <TextCard class="purple-background center" action-location="left" title="Packaging and catering disposables are key to the fast food, takeaway, and events industries. We help you keep up with the latest consumer trends, regulations, and innovations." :body="''" />
    <div style="display: flex;" class="card">
    <div>
      <TextCard 
        :style="'box'"
        :title="'Key changes driving the demand for Sustainable Packaging Solutions.'"
        :body="'The trend toward sustainable food packaging is one of the most significant shifts in the takeaway and disposable packaging markets. There are two key influences driving this sharp rise in demand for environment friendly food packaging in the UK.'" 
        action-location="left"
      />
      <InformationAccordion :accordions="[{
        title: 'Single-Use Plastics Ban (Oct 2023)',
        text: 'It is now illegal to supply single-use plastic cutlery, plates, bowls, trays, polystyrene food containers, and drink cups in England. You can read more here https://www.gov.uk/guidance/single-use-plastics-bans-and-restrictions',
        open: ref(false),
        action: {
          type: 'button',
          function: function (param?: unknown): void {
            throw new Error('Function not implemented.');
          },
          text: undefined,
          icon: ref('a'),
          style: 'button'
        }
      }, {
        title: 'Consumer Demand for Sustainable Packaging Solutions to protect the environment',
        text: 'With growing awareness of environmental issues, consumers are increasingly prioritizing businesses that use eco-friendly materials.',
        open: ref(false),
        action: {
          type: 'button',
          function: function (param?: unknown): void {
            throw new Error('Function not implemented.');
          },
          text: undefined,
          icon: ref('a'),
          style: 'button'
        }
      }]"
      />
    </div>
    <ImageCard :style="'box'" :sources="[{
  source: '/static/images/boxes.webp',
  alternativeText: '',
  text: '',
  link: ''
}]" />
    </div>
    <TextCard action-location="center" class="green-background center" title="Popular Solutions" body="Popular sustainable food packaging solutions include packaging made from compostable, biodegradable, or recyclable materials, such as paper, plant-based plastics, and bagasse (sugarcane pulp)."/>
    <div style="display: flex; gap: 10px">
    <TextCard class="center" action-location="center" title="Recyclable" body="Materials that can be collected, processed, and turned into new products through recycling systems."/>
    <TextCard class="center" action-location="center" title="Biodegradable" body="Materials that break down naturally into elements like water, CO₂, and biomass by microorganisms over time."/>
    <TextCard class="center" action-location="center" title="Compostable" body="Materials that break down fully into non-toxic components under composting conditions, leaving no residue."/>
    </div>
    <div class="card">
      <TextCard 
        :style="'box'" 
        action-location="left" 
        title="Our Bespoke Product Range." 
        body="Richmond Paper Supply offers a wide range of recyclable, compostable, and biodegradable packaging options made from paper, plant-based plastics, and bagasse. <br><br>All products on our website are clearly marked with their sustainable properties but if you have any questions, please don’t hesitate to contact us. We are always happy to explore which is best for you and your business. <br><br>Below are some of our best-selling environmentally friendly packaging products.You can also read more about the different and most popular eco-friendly packaging options at the bottom of this page.<br><br>Or you can shop our sector specific pages for the best-selling eco supplies that are perfect for your business."
        :actions="[
          {
          type: 'link',
          text: 'Contact Us',
          icon: ref('phone'),
          style: 'button',
          URL: '/contact-us'
        }
        ]"
        />
      <ImageCard :sources="[{
  source: '/static/images/pizza.webp',
  alternativeText: '',
  text: '',
  link: ''
}]" />
    </div>
    <TextCard class="center purple-background"
        action-location="left" 
        title="Be inspired - Shop by Sector" 
        />
    <FooterCard />
  </main>
</template>
