<script setup lang="ts">
import { computed } from 'vue';
import { useAuthStore } from '../stores/auth';

const authStore = useAuthStore();
const user = computed(() => authStore.isLoggedIn);

const handleLogout = () => {
  authStore.logout()
};
</script>

<template>
  <div class="card">
    <div v-if="user">
      <h1>
        Welcome!
      </h1>
      <p>This is your protected dashboard. Only authenticated users can see this.</p>
      <div class="profile-box">
        <h2>Your Profile:</h2>
        <pre>{{ JSON.stringify(user, null, 2) }}</pre>
      </div>
      <button @click="handleLogout" class="danger logout-button">
        Logout
      </button>
    </div>
    <div v-else>
       <p>Loading user data or session not found...</p>
    </div>
  </div>
</template>

<style scoped>
h1 {
  margin-top: 0;
}

.profile-box {
  margin-top: 1rem;
  padding: 1rem;
  background-color: #f8f9fa;
  border-radius: 4px;
}

.profile-box h2 {
  margin-top: 0;
  font-size: 1.1rem;
}

pre {
  white-space: pre-wrap;
  word-wrap: break-word;
}

.logout-button {
  margin-top: 1.5rem;
  width: 100%;
}
</style>

