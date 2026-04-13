<script setup lang="ts">
import { ref } from 'vue';
import UserAction, { type LinkItem } from './UserAction.vue';


defineProps<{
  images: string[];
}>()

const actionItem:LinkItem = {
    type: "link",
    URL: "/general-ordering-delivery-conditions",
    text: "Order by 12 midday for next day delivery*",
    icon: ref("local_shipping"),
    style: "button"
}
</script>

<template>
    <div style="display: flex; flex-direction: column; position: relative;">
        <img style="height: 600px; border-radius: 18px;" src="/static/images/hero.webp">
        <div style="position: absolute; top: 20%; left: 5%; width: 35%;">
            <h1 style="font-weight: bold; color: #74A62C;">Welcome to <br><span style="font-weight: bold; color: #800080;">Richmond Paper Supply</span>.</h1>
            <br>
            <h2 style="font-weight: bold; color: gray;">Where you can find all your Takeaway Packaging and Catering Disposables.</h2>
            <br>
            <p style="color: gray;">Richmond Paper Supply Company, is a leading supplier of takeaway packaging and catering disposables based in Liverpool, supplying all the North West, North Wales, and UK.</p>
            <br>
            <br>
            <UserAction action-location="center" :actions="[actionItem]"/>
        </div>
    </div>
</template>
