<script setup lang="ts">
import TextCard from './components/TextCard.vue'
import FooterCard from './components/FooterCard.vue'
import TopHeader from './components/TopHeader.vue'
import HeroCarousel from './components/HeroCarousel.vue';
import TopNavigation from './components/TopNavigation.vue';
import { ref } from 'vue';
import type { ActionItem } from './components/UserAction.vue';
import ImageCard from './components/ImageCard.vue';
import ContactUsForm from './components/ContactUsForm.vue';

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
      title="Custom Printed Takeaway Packaging" 
      :subTitle="'Customise your packaging to include your brand, logo and designs. Stand out from the crowd. Be seen, and build your brand!'" 
      body="At Richmond Paper Supply, we offer a range of custom printed packaging options, allowing you to add your brand to eco-friendly food packaging, from kraft paper grab bags to paper coffee cups." 
      :action="contactUsButton"
    />
    <TextCard class="purple-background center" action-location="left" title="Elevate your brand with custom printed eco-friendly food packaging!" :body="''" />
    <div class="card">
      <TextCard 
        :style="'box'"
        :title="'Richmond Paper Supply Company Ltd'"
        :body="'Takeaway food packaging presents an opportunity build your brand identity, differentiate yourself from the competition and enhance your customer experience. Doing so on eco-friendly food packaging also boosts your sustainability credentials!<br><br>As a trusted eco friendly food packaging supplier, these are our most popular options that will not only help your market your brand, but will also help you to be more sustainable:<br><br><ul><li>Paper Carrier Bags in a range of colours and sizes</li><li>Paper Stout ‘Grab’ Bags in a range of sizes</li><li>Paper Coffee Cups for hot and cold drinks</li><li>Cardboard Pizza Boxes for sweet and savoury foods</li><li>Greaseproof Paper for wrapping food such as burgers, sandwiches, or wraps</li></ul><br><br>Here are some examples from our customers:'" 
        action-location="left"
      />
      <ImageCard :style="'box'" :sources="[{
        source: '/static/images/boxes.webp',
        alternativeText: '',
        text: '',
        link: ''
      }, {
        source: '/static/images/boxes.webp',
        alternativeText: '',
        text: '',
        link: ''
      }]" 
      />
    </div>
    <div class="card">
      <div style="width: 50%;">
      <TextCard 
        :style="'box'"
        :title="'Richmond Paper Supply Company Ltd'"
        :body="'Takeaway food packaging presents an opportunity build your brand identity, differentiate yourself from the competition and enhance your customer experience. Doing so on eco-friendly food packaging also boosts your sustainability credentials!<br><br>As a trusted eco friendly food packaging supplier, these are our most popular options that will not only help your market your brand, but will also help you to be more sustainable:<br><br><ul><li>Paper Carrier Bags in a range of colours and sizes</li><li>Paper Stout ‘Grab’ Bags in a range of sizes</li><li>Paper Coffee Cups for hot and cold drinks</li><li>Cardboard Pizza Boxes for sweet and savoury foods</li><li>Greaseproof Paper for wrapping food such as burgers, sandwiches, or wraps</li></ul><br><br>Here are some examples from our customers:'" 
        action-location="left"
      />
      </div>
      <ContactUsForm 
        :style="'box'"
        :title="'Richmond Paper Supply Company Ltd'"
        :body="'Takeaway food packaging presents an opportunity build your brand identity, differentiate yourself from the competition and enhance your customer experience. Doing so on eco-friendly food packaging also boosts your sustainability credentials!<br><br>As a trusted eco friendly food packaging supplier, these are our most popular options that will not only help your market your brand, but will also help you to be more sustainable:<br><br><ul><li>Paper Carrier Bags in a range of colours and sizes</li><li>Paper Stout ‘Grab’ Bags in a range of sizes</li><li>Paper Coffee Cups for hot and cold drinks</li><li>Cardboard Pizza Boxes for sweet and savoury foods</li><li>Greaseproof Paper for wrapping food such as burgers, sandwiches, or wraps</li></ul><br><br>Here are some examples from our customers:'" 
        action-location="left"
      />
    </div>
    <TextCard action-location="center" class="green-background center" title="Best Selling Sustainable Food Packaging Suitable for Custom Printing"/>
    <TextCard action-location="center" class="purple-background center" title="Best Selling Products Suitable for Custom Printing"/>
    <TextCard action-location="center" class="green-background center" title="Key Benefits Of Customised Packaging."/>
    <TextCard action-location="center" class="purple-background center" title="Key Benefits of Environmentally Friendly Custom Branded Packaging"/>
    <div class="card">
      <TextCard :style="'box'" action-location="center" body="At Richmond Paper Supply, we’ve always believed that good service makes all the difference. For us, it’s not just about supplying paper and packaging — it’s about making life easier for our customers.<br><br>We’re proud to offer high-quality products at fair prices, backed by a team that truly cares. Whether you’re stocking up on essentials or looking for the right packaging solution, we’re here to help with advice, quick service, and a smile.<br><br>We also know how important it is to think about the future. That’s why we offer a growing range of environment friendly food packaging — giving you choices that are better for the planet without compromising on performance.<br><br>At Richmond Paper Supply, our promise is simple: great products, great prices, and the kind of customer service you’ll want to come back for.<br><br>Contact us today to discuss how we can help you!"/>
      <ImageCard :sources="[{
  source: '/static/images/pizza.webp',
  alternativeText: '',
  text: '',
  link: ''
}]" />
    </div>
    <FooterCard />
  </main>
</template>
