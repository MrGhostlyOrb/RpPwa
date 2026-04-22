<script setup lang="ts">
import TextCard from './components/TextCard.vue'
import FooterCard from './components/FooterCard.vue'
import TopHeader from './components/TopHeader.vue'
import HeroCarousel from './components/HeroCarousel.vue';
import TopNavigation from './components/TopNavigation.vue';
import { ref } from 'vue';
import type { ActionItem } from './components/UserAction.vue';
import ContactUsForm from './components/ContactUsForm.vue';
import VarCard from './components/VarCard.vue';
import UserAction from './components/UserAction.vue';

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
    <HeroCarousel :images="['x.png']" title="Samples" :subTitle="''" body="" :actions="[contactUsButton]" />
    <TextCard class="purple-background center" action-location="left"
      title="We are happy to send samples of our products - let us know what you are looking for" :body="''" />
    <VarCard :rounded="true" :padding="true">
      <div>
      <p>
        We know how important it is to feel confident in the products you choose.
        That’s why we’re happy to provide samples, so you can see and test the quality
        for yourself before placing an order.<br><br>

        Simply give us a call to chat through which products you’re interested in,
        and we’ll be glad to arrange samples for you.<br><br>

        If you’d prefer to email us, simply send us a message using the enquiry form,
        detailing the product samples you are interested to receive.<br><br>

        Alternatively, if you are in the Liverpool area, we are always happy to discuss
        your needs in person.
      </p>
      <br>
      <UserAction :action-location="'left'" :actions="[contactUsButton]"/>
    </div>
      <br>
      <ContactUsForm />
    </VarCard>
    <TextCard class="green-background center" action-location="left" title="Shop Best Selling Eco-Friendly Packaging"
      :body="''" />
    <TextCard class="purple-background center" action-location="left" title="Shop Best Selling Products" :body="''" />
    <FooterCard />
  </main>
</template>
