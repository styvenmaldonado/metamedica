<script setup lang="ts">
import { computed, onMounted } from 'vue';
import { useAuthStore } from '../stores/auth';
import { RouterLink } from 'vue-router';

const authStore = useAuthStore();
const isLoggedIn = computed(() => authStore.isLoggedIn);

// Handles the standard login flow when a user clicks the login button.
const handleLogin = () => {
  authStore.login();
};

// This is here for convenience, but logout is often handled in a global component.
const handleLogout = () => {
  authStore.logout();
};

// On component mount, check for SMART on FHIR launch parameters.
// If they exist, it's a "standalone launch" and we should initiate the login flow immediately.
onMounted(() => {
  const launchParams = new URLSearchParams(window.location.search);
  const launch = launchParams.get('launch');
  const aud = launchParams.get('aud'); // aud is the FHIR server URL

  // If 'launch' and 'aud' are present, we assume it's a SMART launch
  // and redirect to the BFF login, passing the params along.
  if (launch && aud) {
    // Note: launchParams currently ignored by PKCE flow
    authStore.login();
  }
});
</script>

<template>
  <div class="card">
    <h1>Welcome to Metamedica</h1>
    <p>This is the public home page. Anyone can see this content.</p>

    <div class="info-section" v-if="isLoggedIn">
      <p>
        The notification system is now active. You can check your notifications using the bell icon in the navigation bar.
      </p>
    </div>

    <div class="actions">
      <div v-if="!isLoggedIn">
        <button @click="handleLogin" class="primary">
          Login
        </button>
      </div>
      <div v-else class="authenticated-actions">
        <p class="success-message">You are logged in.</p>
        <RouterLink to="/dashboard" class="button-link">
          Go to Dashboard
        </RouterLink>
        <button @click="handleLogout" class="danger">
          Logout
        </button>
      </div>
    </div>
  </div>
</template>

<style scoped>
h1 {
  margin-top: 0;
}

.actions {
  margin-top: 1.5rem;
}

.authenticated-actions {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 1rem;
}

.success-message {
  color: #28a745;
  font-weight: 600;
}

.button-link {
  display: inline-block;
  padding: 0.5rem 1rem;
  background-color: #e9ecef;
  color: #333;
  text-decoration: none;
  border-radius: 4px;
  font-weight: 600;
}

.button-link:hover {
  background-color: #dee2e6;
}

.info-section {
  margin: 1.5rem 0;
  padding: 1rem;
  background-color: #f0fdf4;
  border-left: 4px solid #4ade80;
  color: #166534;
}
</style>
