<script setup lang="ts">
import { onMounted } from 'vue'
import TextCard, { type ActionItem } from './components/TextCard.vue'
import ListCard, { type ListCardItem } from './components/ListCard.vue'
import ImageCard, { type ImageItem } from './components/ImageCard.vue'
import FrameCard from './components/FrameCard.vue'
import FooterCard from './components/FooterCard.vue'
import CookiePopup from './components/CookiePopup.vue'

let deferredPrompt: BeforeInstallPromptEvent | null

const env = window.__ENV__ || {}
console.log(env)

onMounted(() => {
  window.addEventListener('beforeinstallprompt', (event) => {
    event.preventDefault()
    deferredPrompt = event
  })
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
    beforeinstallprompt: BeforeInstallPromptEvent
  }
}

declare global {
  interface Window {
    __ENV__?: {
      CDN_URL?: string
    }
  }
}

const isAvaliable = () => {
  const date = new Date()
  const hours = date.getHours()
  const day = date.getDay()
  // Monday - Thursday
  if (hours > 8 && hours < 18 && day !== 0 && day !== 6 && day !== 5) {
    return true
  }
  // Friday
  else if (hours > 8 && hours < 17 && day === 5) {
    return true
  }
  return false
}
const welcomeLinks: ListCardItem[] = [
  {
    URL: isAvaliable() ? 'tel:01519331000' : undefined,
    URLText: '0151 933 1000',
    text: `Call Us - ${isAvaliable() ? 'Avalilable Now' : 'Unavaliable'}`,
  },
  {
    URL: 'mailto:orders@richmondpapersupply.co.uk',
    URLText: 'orders@richmondpapersupply.co.uk',
    text: 'Email Us',
  },
]
const cokeBanner: ImageItem = {
  source: `${env.CDN_URL}/coke_promotion_banner.webp`,
  alternativeText: 'Coke promotional banner',
}
const productImages: ImageItem[] = [
  {
    source: `${env.CDN_URL}/product-images?product=coke`,
    alternativeText: 'Coke cans',
  },
  {
    source: `${env.CDN_URL}/product-images?product=blue_roll`,
    alternativeText: 'blue roll',
  },
  {
    source: `${env.CDN_URL}/product-images?product=boxes`,
    alternativeText: 'takeaway boxes',
  },
  {
    source: `${env.CDN_URL}/product-images?product=oil`,
    alternativeText: 'oil',
  },
]
const map = new URL(
  'https://www.google.com/maps/embed?pb=!1m18!1m12!1m3!1d2376.780816780743!2d-2.9959086840036453!3d53.43662717564587!2m3!1f0!2f0!3f0!3m2!1i1024!2i768!4f13.1!3m3!1m2!1s0x487b215686769ab7%3A0xca6da70eae71011b!2sRichmond%20Paper%20Supply%20Co%20(Liverpool)%20Ltd!5e0!3m2!1sen!2suk!4v1592943978749!5m2!1sen!2suk',
)

const installButton: ActionItem = {
  type: 'button',
  text: 'install',
  function: () => {
    if (deferredPrompt) {
      deferredPrompt.prompt()
      deferredPrompt.userChoice.then(() => {
        deferredPrompt = null
      })
    }
  },
  icon: 'system_update',
}
</script>

<template>
  <header style="min-height: 60px">
    <section
      onclick="location.href='/'"
      class=""
      style="display: flex; gap: 5px; margin-left: 15px"
    >
      <span class="material-icons heading"> attach_file </span>
      <a href="/" class="heading">Richmond Paper Supply</a>
    </section>
  </header>
  <br />
  <main>
    <TextCard
      title="Welcome to Richmond Paper Supply"
      body="Founded 1936, supplying all your packaging
								needs."
      :actions="[installButton]"
    />
    <ListCard :listCardItems="welcomeLinks" />
    <ImageCard :sources="[cokeBanner]" />
    <ImageCard :sources="productImages" title="Our Products" />
    <FrameCard title="Find Us" :source="map" />
    <FooterCard />
    <a :href="isAvaliable() ? 'tel:01519331000' : undefined" class="action floating-action"
      ><span class="material-icons" style="padding-right: 5px">phone</span>Call Now{{
        isAvaliable() ? ' - Avaliable' : ' - Unavaliable'
      }}</a
    >
  </main>
  <CookiePopup />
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
