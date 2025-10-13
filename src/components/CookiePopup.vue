<script setup lang="ts">
import { onMounted, ref } from 'vue'
import TextCard from './TextCard.vue'
import type { ButtonItem } from './UserAction.vue'

const cookiesAccepted = ref(false)
const cookieDialog = ref<HTMLDialogElement | null>(null)

onMounted(() => {
  cookiesAccepted.value = sessionStorage.getItem('pageLoad') === 'true'
  if (!cookiesAccepted.value && cookieDialog.value) {
    cookieDialog.value.showModal()
  }
})

const acceptCookies = () => {
  sessionStorage.setItem('pageLoad', 'true')
  cookiesAccepted.value = true
  cookieDialog.value?.close()
}

const rejectCookies = () => {
  sessionStorage.setItem('pageLoad', 'false')
  cookiesAccepted.value = true
  cookieDialog.value?.close()
}

const cookiesAcceptButton: ButtonItem = {
  type: 'button',
  function: () => acceptCookies(),
  text: 'accept',
  style: 'button',
}

const cookiesDeclineButton: ButtonItem = {
  type: 'button',
  function: () => rejectCookies(),
  text: 'decline',
  style: 'button',
}
</script>

<template>
  <dialog class="modal" ref="cookieDialog">
    <TextCard
      action-location="center"
      title="Cookies!"
      body="<p>This is the Cookie Policy for Richmond Paper Supply, accessible from our <a href='/privacy'>privacy page</a>.</p><p> For more general information on cookies, please read <a href='https://www.cookieconsent.com/what-are-cookies/'>What Are Cookies</a>.</p> <p>Link to our <a href='/privacy'>cookie policy</a></p>"
      :actions="[cookiesAcceptButton, cookiesDeclineButton]"
    />
  </dialog>
</template>
