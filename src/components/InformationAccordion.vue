<script setup lang="ts">
import { type Ref } from 'vue'
import UserAction, { type ActionItem } from './UserAction.vue'

export type AccordionItem = {
    title: string
    text: string
    open: Ref<boolean>
    action: ActionItem
}
defineProps<{
    accordions: AccordionItem[]
}>()
</script>

<template>
    <div class="text-card" v-for="(accordion, index) in accordions" :key="index">
        <div class="accordion-header" v-on:click="
        () => {
            accordion.open.value = !accordion.open.value
            if (accordion.action.icon?.value == 'keyboard_arrow_down') {
                accordion.action.icon.value = 'keyboard_arrow_up'
            }
            else if (accordion.action.icon?.value == 'keyboard_arrow_up') {
                accordion.action.icon.value = 'keyboard_arrow_down'
            }
        }
    ">
            <h2>{{ accordion.title }}</h2>
            <UserAction action-location="center" :actions="[accordion.action]" />
        </div>
        <br v-if="accordion.open.value">
        <p v-if="accordion.open.value">{{ accordion.text }}</p>
    </div>
</template>
