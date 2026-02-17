<script setup lang="ts">
import { useAuthStore } from '@/stores/auth';
import { storeToRefs } from 'pinia';

const authStore = useAuthStore();
// Use storeToRefs to keep reactivity on destructured properties
const { isLoggedIn, user, isAuthLoading } = storeToRefs(authStore);
</script>

<template>
  <div class="profile-view">
    <h1>User Profile</h1>
    <div v-if="isAuthLoading" class="loading">
      <p>Loading user data...</p>
    </div>
    <div v-else-if="isLoggedIn && user" class="profile-details">
      <p><strong>ID:</strong> {{ user.id }}</p>
      <p><strong>Name:</strong> {{ user.name }}</p>
      <p><strong>Email:</strong> {{ user.email }}</p>
    </div>
    <div v-else>
      <p>Please log in to see your profile.</p>
    </div>
  </div>
</template>

<style scoped>
.profile-view {
  padding: 2rem;
  font-family: sans-serif;
}
.loading, .profile-details {
  border: 1px solid #ccc;
  padding: 1rem;
  border-radius: 8px;
  background-color: #f9f9f9;
}
</style>
