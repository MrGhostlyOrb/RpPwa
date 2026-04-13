<script setup lang="ts">
import type { ActionItem } from './UserAction.vue';
import TextCard from './TextCard.vue';
import ImageCard from './ImageCard.vue';
import type { ImageItem } from '../types/ImageItem';
import ListCard, { type ListCardItem } from './ListCard.vue';
import { ref } from 'vue';

const aboutUsLink: ActionItem = 
  {
    URL: '/about-us',
    text: 'About Us',
    type: 'link',
    style: "link",
  }

  const shopLink: ActionItem = 
  {
    URL: '/shop',
    text: 'Shop',
    type: 'link',
    style: "link",
  }
  const customisedProductsLink: ActionItem = 
  {
    URL: '/customised',
    text: 'Customised Products',
    type: 'link',
    style: "link",
  }
  const offersLink: ActionItem = 
  {
    URL: '/offers',
    text: 'Offers',
    type: 'link',
    style: "link",
  }
  const samplesLink: ActionItem = 
  {
    URL: '/samples',
    text: 'Samples',
    type: 'link',
    style: "link",
  }
  const contactUsLink: ActionItem = 
  {
    URL: '/contact-us',
    text: 'Contact Us',
    type: 'link',
    style: "link",
  }
  const careersLink: ActionItem = 
  {
    URL: '/careers',
    text: 'Careers',
    type: 'link',
    style: "link",
  }

  const sustainabilityLink: ActionItem = 
  {
    URL: '/sustainability',
    text: 'Sustainability',
    type: 'link',
    style: "link",
  }
  const legalInfoLink: ActionItem = 
  {
    URL: '/legal-customer-information',
    text: 'Legal Info',
    type: 'link',
    style: "link",
  }
  const deliveryLink: ActionItem = 
  {
    URL: '/delivery',
    text: 'Delivery',
    type: 'link',
    style: "link",
  }
  const returnsAndrefundsLink: ActionItem = 
  {
    URL: '/refund_returns',
    text: 'Returns & Refunds',
    type: 'link',
    style: "link",
  }
  const cookiePolicyLink: ActionItem = 
  {
    URL: '/cookies-policy',
    text: 'Cookie Policy',
    type: 'link',
    style: "link",
  }
  const privacyPolicyLink: ActionItem = 
  {
    URL: '/privacy-policy',
    text: 'Privacy Policy',
    type: 'link',
    style: "link",
  }
  const myAccountLink: ActionItem = 
  {
    URL: '/my-account',
    text: 'My Account',
    type: 'link',
    style: "link",
  }
  const wishListLink: ActionItem = 
  {
    URL: '/wishlist',
    text: 'Wish List',
    type: 'link',
    style: "link",
  }
  const termsAndConditionsLink: ActionItem = 
  {
    URL: '/terms-and-conditions',
    text: 'Terms & Conditions',
    type: 'link',
    style: "link",
  }

const logo: ImageItem = {
  source: "static/images/richmond-logo-white.webp",
  alternativeText: '',
  text: '',
  link: '/'
}

const companyLinks: ListCardItem[] = [
  {
    actions: [aboutUsLink]
  }
  ,{
    actions: [shopLink]
  },{
    actions: [customisedProductsLink]
  },{
    actions: [offersLink]
  },{
    actions: [samplesLink]
  },{
    actions: [contactUsLink]
  },{
    actions: [careersLink]
  }
]

const importantLinks: ListCardItem[] = [
  {
    actions: [sustainabilityLink]
  }
  ,{
    actions: [legalInfoLink]
  },{
    actions: [deliveryLink]
  },{
    actions: [returnsAndrefundsLink]
  },{
    actions: [termsAndConditionsLink]
  },{
    actions: [cookiePolicyLink]
  },{
    actions: [privacyPolicyLink]
  },{
    actions: [myAccountLink]
  },{
    actions: [wishListLink]
  }
]

const facebookLink:ActionItem = {
    URL: 'https://www.facebook.com/richmondpaperco/',
    type: 'link',
    style: "button",
    icon: ref('facebook')
  }
  const instagramLink:ActionItem = {
    URL: 'https://www.instagram.com/richmondpaperco/',
    type: 'link',
    style: "button",
    icon: ref('instagram')
  }
  const youtubeLink:ActionItem = {
    URL: '',
    type: 'link',
    style: "button",
    icon: ref('youtube')
  }

const socialMediaLinks: ListCardItem[] = [{
  actions: [facebookLink]
}, {
  actions: [instagramLink]
}, {
  actions: [youtubeLink]
}]
</script>

<template>
  <div class="card">
    <div style="height: 100%; width: 25%">
    <ImageCard :sources="[logo]"/>
    <TextCard actionLocation="center" :style="'box'" :body="'Established in 1936, we offer reliable, sustainable, and affordable packaging with top-notch customer service.<br>Richmond Paper Supply Company (Liverpool) Ltd<br>VAT Number: GB 164 9502 51<br>Company number: 00572995'" />
    </div><div style="height: 100%; width: 25%">
    <TextCard actionLocation="left" :style="'box'" :title="'Contact'" :body="'0151 9331000<br>orders@richmondpapersupply.co.uk<br><br><b>Trading Address</b><br>Richmond Paper Supply<br>Company (Liverpool) Ltd<br>1-3 Forge Street, Bootle, L20 8JG<br>Registered Office Address<br><br>c/o Lerman Quaile 1 Mortimer Street, Birkenhead, CH41 5EU'" />
    <ListCard :actionLocation="'left'" :title="'Social Media'" :listCardItems="socialMediaLinks" />
    </div>
    <div style="height: 100%; width: 25%">
    <ListCard :actionLocation="'left'" :title="'Company'" :listCardItems="companyLinks" />
    </div>
    <div style="height: 100%; width: 25%">
    <ListCard :actionLocation="'left'" :title="'Important Links'" :listCardItems="importantLinks" />
    </div>
  </div>
</template>
