<script setup lang="ts">

</script>

<template>
    <form style="display: flex; flex-direction: column;">
        <label for="name">Your Name</label>
        <input type="text" name="name" id="name" required/>
        <label for="company-name">Company Name</label>
        <input type="text" name="company-name" id="company-name" required/>
        <label for="contact-number">Contact Number</label>
        <input type="text" name="contact-number" id="contact-number" required/>
        <label for="email-address">Email Address</label>
        <input type="text" name="email-address" id="email-address" required/>
        <label for="requirements">Your Requirements</label>
        <input type="text" name="requirements" id="requirements"/>
        <input type="submit" value="Send"/>
    </form>
</template>
