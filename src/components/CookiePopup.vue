<script setup lang="ts">
import { onMounted, ref } from 'vue'
import TextCard, { type ButtonItem } from './TextCard.vue'

const cookiesAccepted = ref(false)

onMounted(() => {
  cookiesAccepted.value = sessionStorage.getItem('pageLoad') === 'true'
})

const acceptCookies = () => {
  sessionStorage.setItem('pageLoad', 'true')
  cookiesAccepted.value = true
}

const rejectCookies = () => {
  sessionStorage.setItem('pageLoad', 'false')
  cookiesAccepted.value = true
}

const cookiesAcceptButton: ButtonItem = { type: 'button', function: acceptCookies, text: 'accept' }

const cookiesDeclineButton: ButtonItem = {
  type: 'button',
  function: rejectCookies,
  text: 'decline',
}
</script>

<template>
    <dialog class="modal" :open="!cookiesAccepted">
    <TextCard
      action-location="center"
      title="Cookies!"
      body="<p>This is the Cookie Policy for Richmond Paper Supply, accessible from our <a href='/privacy'>privacy page</a>.</p><p> For more general information on cookies, please read <a href='https://www.cookieconsent.com/what-are-cookies/'>What Are Cookies</a>.</p> <p>Link to our <a href='/privacy'>cookie policy</a></p>"
      :actions="[cookiesAcceptButton, cookiesDeclineButton]"
    />
  </dialog>
</template>
