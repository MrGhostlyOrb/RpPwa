<script setup lang="ts">
import { onMounted, ref } from 'vue'
import TextCard from './components/TextCard.vue'
import FooterCard from './components/FooterCard.vue'
import CookiePopup from './components/CookiePopup.vue'
import TopHeader from './components/TopHeader.vue'
import type { ActionItem, ButtonItem, LinkItem } from './components/UserAction.vue'
import TopNavigation from './components/TopNavigation.vue'
import ProductCategories, { type ProductCategory } from './components/ProductCategories.vue'
import HeroCarousel from './components/HeroCarousel.vue'
import InformationAccordion from './components/InformationAccordion.vue'
import ImageRack from './components/ImageRack.vue'
import ProductList from './components/ProductList.vue'
import { useShopStore } from './stores/shopStore'
import type { Product } from './types/Product'
import VarCard from './components/VarCard.vue'

let deferredPrompt: BeforeInstallPromptEvent | null

const env = window.__ENV__ || {}
console.log(env)

onMounted(() => {
  window.addEventListener('beforeinstallprompt', (event) => {
    event.preventDefault()
    deferredPrompt = event
  })
  deferredPrompt?.prompt()
})

interface BeforeInstallPromptEvent extends Event {
  readonly platforms: string[]
  readonly userChoice: Promise<{
    outcome: 'accepted' | 'dismissed'
    platform: string
  }>
  prompt(): Promise<void>
}

declare global {
  interface WindowEventMap {
    beforeinstallprompt: BeforeInstallPromptEvent;
  }
}

declare global {
  interface Window {
    __ENV__?: {
      CDN_URL?: string;
      ENVIRONMENT?: string;
    }
  }
}

const contactUsButton: ActionItem = {
  type: 'link',
  text: `Contact Us`,
  URL: `/contact`,
  icon: ref('phone'),
  style: "button",
}

const productCategories: ProductCategory[] = [
  { name: "Bags & Carriers", image: new URL(`${window.location.origin}/static/images/bags.webp`), location: new URL(`${env.CDN_URL}/product-images?product=oil`) },
  { name: "Boxes & Containers", image: new URL(`${window.location.origin}/static/images/boxes.webp`), location: new URL(`${env.CDN_URL}/product-images?product=oil`) },
  { name: "Cups, Lids, Glasses & Straws", image: new URL(`${window.location.origin}/static/images/drinks.webp`), location: new URL(`${env.CDN_URL}/product-images?product=oil`) },
  { name: "Cutlery, Plates, Bowls & Napkins", image: new URL(`${window.location.origin}/static/images/cutlery.webp`), location: new URL(`${env.CDN_URL}/product-images?product=oil`) },
  { name: "Food Wrap", image: new URL(`${window.location.origin}/static/images/wraps.webp`), location: new URL(`${env.CDN_URL}/product-images?product=oil`) },
  { name: "Catering Disposables", image: new URL(`${window.location.origin}/static/images/blue.webp`), location: new URL(`${env.CDN_URL}/product-images?product=oil`) },
  { name: "Food & Soft Drinks", image: new URL(`${window.location.origin}/static/images/food.webp`), location: new URL(`${env.CDN_URL}/product-images?product=oil`) },
  { name: "Seasonal & End of Line", image: new URL(`${window.location.origin}/static/images/xmas.webp`), location: new URL(`${env.CDN_URL}/product-images?product=oil`) }
]

const arrow1: ButtonItem = {
  type: 'button',
  function: () => { },
  text: '',
  icon: ref('keyboard_arrow_down'),
  style: 'none',
}
const arrow2: ButtonItem = {
  type: 'button',
  function: () => { },
  text: '',
  icon: ref('keyboard_arrow_down'),
  style: 'none',
}
const arrow3: ButtonItem = {
  type: 'button',
  function: () => { },
  text: '',
  icon: ref('keyboard_arrow_down'),
  style: 'none',
}
const arrow4: ButtonItem = {
  type: 'button',
  function: () => { },
  text: '',
  icon: ref('keyboard_arrow_down'),
  style: 'none',
}

const accordions = [
  {
    title: 'Established in 1936',
    text: 'Established in 1936 we are a family-owned and operated business focused on delivering great customer service and a comprehensive range of competitively priced of products that also meet the need for sustainable, reliable, and user-friendly packaging.',
    open: ref(false),
    action: arrow1
  },
  {
    title: 'Modern Day Richmond',
    text: 'Today, we are proud to supply a broad range of customers including takeaways, restaurants, bars, fish and chip shops, pizza and burger bars, events and catering businesses, ice cream and dessert stores, coffee bars, tea shops, sandwich bars, delis, dark kitchens, private and public organisations.',
    open: ref(false),
    action: arrow2
  },
  {
    title: 'All Your Packaging Needs',
    text: 'Our comprehensive range offer contains all your takeaway packaging essentials, from plastic glasses and lids to paper bags and carriers, compostable coffee cups and paper straws. You can select from a broad range of takeaway packaging for hot and cold foods including paper boxes for food like pizza or burgers, plastic and foil containers, poke bowls, noodle boxes, trays, and much more! <br>Our lines are available in different size options, colours, and print. We also offer customised food packaging. Whether you are looking for branded coffee cups, bespoke burger wraps, printed brown bags, or any other custom branded packaging, we are happy to help.',
    open: ref(false),
    action: arrow3
  },
  {
    title: 'Sustainable & Eco Friendly Packaging',
    text: 'Richmond Paper Supply is also a trusted eco friendly food packaging supplier. We offer the most sustainable and eco friendly food packaging available, from bagasse-based biodegradable packaging to paper, cardboard and wood-based disposables.',
    open: ref(false),
    action: arrow4
  }
]

const shopStore = useShopStore()
const initialProducts: Product[] = [
  {
    name: 'oil',
    description: 'oil',
    image: {
      source: `${env.CDN_URL}/product-images?product=oil`, alternativeText: 'oil',
      text: '',
      link: ''
    },
    price: NaN,
    id: '1',
    quantity: 1,
  },
  {
    name: 'coke',
    description: 'coke',
    image: {
      source: `${env.CDN_URL}/product-images?product=coke`, alternativeText: 'coke',
      text: '',
      link: ''
    },
    price: NaN,
    id: '12',
    quantity: 1,
  },
  {
    name: 'blue roll',
    description: 'blue roll',
    image: {
      source: `${env.CDN_URL}/product-images?product=blue_roll`,
      alternativeText: 'blue_roll',
      text: '',
      link: ''
    },
    price: NaN,
    id: '123',
    quantity: 1,
  },
  {
    name: 'boxes',
    description: 'boxes',
    image: {
      source: `${env.CDN_URL}/product-images?product=boxes`, alternativeText: 'boxes',
      text: '',
      link: ''
    },
    price: NaN,
    id: '1234',
    quantity: 1,
  },
]

shopStore.setProducts(initialProducts)

const deliveryButton: LinkItem = {
    type: "link",
    URL: "/general-ordering-delivery-conditions",
    text: "Order by 12 midday for next day delivery*",
    icon: ref("local_shipping"),
    style: "button"
}
</script>

<template>
  <TopHeader />
  <TopNavigation />
  <br />
  <main>
    <ProductCategories :categories="productCategories" />
    <HeroCarousel 
      :images="['x.png']" 
      title="'Welcome to <br><span class='purple-text' style='font-weight: bold;'>Richmond Paper Supply</span>.'" 
      subTitle="Where you can find all your Takeaway Packaging and Catering Disposables." 
      body="Richmond Paper Supply Company, is a leading supplier of takeaway packaging and catering disposables based in Liverpool, supplying all the North West, North Wales, and UK."
      :actions="[deliveryButton]"
      />
    <h2>All About Richmond Paper Supply.</h2>
    <InformationAccordion :accordions="accordions" />
    <TextCard actionLocation="center" :title="'Be Inspired - Shop by Sector'" class="purple-background center"/>
    <ImageRack :sources="[
      {source: '/static/images/burger.webp', alternativeText: 'burger', text: 'Burger & Pizza Bars', link: '/'}, 
      {source: '/static/images/burger.webp', alternativeText: 'burger', text: 'Cafes & Dessert Shops', link: '/'},
      {source: '/static/images/burger.webp', alternativeText: 'burger', text: 'Takeaways & Resturants', link: '/'},
      {source: '/static/images/burger.webp', alternativeText: 'burger', text: 'Fish & Chip Shops', link: '/'}
      ]"/>  
    <TextCard actionLocation="center" :title="'Shop Best-Selling Eco-Friendly Packaging'" class="green-background center"/>
    <ProductList :products="shopStore.products"/>
    <TextCard actionLocation="center" :title="'Shop by Category'" class="green-background center"/>
    <div class="image-rack-grid">
      <VarCard :imageCard="true" :padding="false" :rounded="true" :clickable="true" :image="{source: '/static/images/burger.webp', alternativeText: 'burger', text: 'Catering Disposables', link: '/'}" :style="'box'"/>
      <VarCard :imageCard="true" :padding="true" :rounded="true" :clickable="true" :image="{source: '/static/images/burger.webp', alternativeText: 'burger', text: 'Food & Soft Drinks', link: '/'}"/>
      <VarCard :imageCard="true" :padding="true" :rounded="true" :clickable="true" :image="{source: '/static/images/burger.webp', alternativeText: 'burger', text: 'Food Wrap', link: '/'}"/>
      <VarCard :imageCard="true" :padding="true" :rounded="true" :clickable="true" :image="{source: '/static/images/burger.webp', alternativeText: 'burger', text: 'Platters Cutlery Plates Bowls & Napkins', link: '/'}"/>
      <VarCard :imageCard="true" :padding="true" :rounded="true" :clickable="true" :image="{source: '/static/images/burger.webp', alternativeText: 'burger', text: 'Seasonal & Offers', link: '/'}"/>
      <VarCard :imageCard="true" :padding="true" :rounded="true" :clickable="true" :image="{source: '/static/images/burger.webp', alternativeText: 'burger', text: 'Takeaway Boxes & Containers', link: '/'}"/>
      <VarCard :imageCard="true" :padding="true" :rounded="true" :clickable="true" :image="{source: '/static/images/burger.webp', alternativeText: 'burger', text: 'Takeaway Cups Lids Glasses & Straws', link: '/'}"/>
      <VarCard :imageCard="true" :padding="true" :rounded="true" :clickable="true" :image="{source: '/static/images/burger.webp', alternativeText: 'burger', text: 'Takeaway Trays', link: '/'}"/> 
    </div>
    <TextCard actionLocation="left" 
      :title="'Why Choose Richmond Paper Supply?'" 
      :body="'Our catering disposables range includes all your essential non-food items from serviettes, cutlery, plates and bowls to food-grade gloves, cater wrap, and centre feed rolls. We also supply soft drinks, fat, oil, sauces, and other food products in high demand in outlets such as fish and chip shops, burger bars, cafes, and catered events.<br><br>We are always available to help you select the most suitable and cost-effective products for your business, offering advice and recommendations based on our extensive experience working with the takeaway and catering market, so please do get in touch to explore how we can help you.'"
      :actions="[contactUsButton]"
    />
    <TextCard actionLocation="center"
      :title="'Just Some of Our Suppliers'" 
    />
    <TextCard actionLocation="center"
      :title="'Hear from our happy clients'" 
    />
  </main>
  <FooterCard/>
  <CookiePopup />
</template>
