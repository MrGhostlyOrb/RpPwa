<script setup lang="ts">
import TextCard from './components/TextCard.vue'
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
      title="About Richmond Paper Supply Company Liverpool" 
      :subTitle="'A Family Run Business Since 1936'" 
      body="Did you know that Richmond Paper Supply’s name came about as the business was originally located just off Great Homer Street, in Richmond Row, Liverpool?<br><br>We are still proudly based in South Liverpool and today have a larger warehouse, based in Bootle L20. Come and visit us – you are most welcome." 
      :actions="[contactUsButton]"
    />
    <TextCard class="purple-background center" action-location="left" title="Supplying Takeaway Packaging and Catering Disposables For Over 75 years" :body="''" />
    <div style="display: flex;" class="card">
    <div>
      <TextCard 
        :style="'box'"
        :title="'Richmond Paper Supply Company Ltd'"
        :body="'Richmond Paper Supply Company Ltd was established in 1936 by Francis Gavin (Senior) or ‘Frank’ as he was known to his family, friends, and customers. Frank Senior passed away almost 40 years ago now, but his family is still very much involved in the business.<br>Today, his son, also called Frank, his grandchildren, and great-grandchildren all play a part in continuing the growth of the successful business that he started all those years ago!'" 
        action-location="left"
      />
      <TextCard
        :style="'box'"
        :title="'The Colour Purple – A Passionate Compromise!'"
        :body="'Our company brand colours are not a random choice but a compromise between the colours of the two main football teams in Liverpool, where our business is based. Neither family member could agree to red or blue, and so purple was chosen, so that everyone was happy! <br>That’s why we also have purple bins in Liverpool!'" 
        action-location="left"
      />
    </div>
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
}]" />
    </div>
    <TextCard action-location="center" class="green-background center" title="Learn about Richmond Paper Supply's story"/>
    <TextCard action-location="center" class="purple-background center" title="Why Choose Us?"/>
    <TextCard action-location="center" body="“We have been using Richmond Packaging for the last 11 years. They are a true family business who look after our business needs regarding all our packaging. They are completely transparent and competitively priced and offer regular weekly deliveries. We have tried other companies but they are just not as reliable and competitively priced as Richmond Packaging. Thank You 🤩”"/>
    <TextCard action-location="center" class="green-background center" title="Great Service That Makes A Difference"/>
    <div class="card">
      <TextCard :style="'box'" action-location="center" body="At Richmond Paper Supply, we’ve always believed that good service makes all the difference. For us, it’s not just about supplying paper and packaging — it’s about making life easier for our customers.<br><br>We’re proud to offer high-quality products at fair prices, backed by a team that truly cares. Whether you’re stocking up on essentials or looking for the right packaging solution, we’re here to help with advice, quick service, and a smile.<br><br>We also know how important it is to think about the future. That’s why we offer a growing range of environment friendly food packaging — giving you choices that are better for the planet without compromising on performance.<br><br>At Richmond Paper Supply, our promise is simple: great products, great prices, and the kind of customer service you’ll want to come back for.<br><br>Contact us today to discuss how we can help you!"/>
      <ImageCard :sources="[{
  source: '/static/images/pizza.webp',
  alternativeText: '',
  text: '',
  link: ''
}]" />
    </div>
    
  </main>
  <FooterCard />
</template>
