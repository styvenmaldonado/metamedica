<script setup lang="ts">
import { ref, onMounted } from 'vue';
import api from '../services/api';

interface Client {
  id: string;
  name: string;
  email: string;
}

const clients = ref<Client[]>([]);
const isLoading = ref(true);
const error = ref<string | null>(null);

const fetchClients = async () => {
  try {
    const { data } = await api.get<Client[]>('/api/v1/clients');
    clients.value = data;
  } catch (err: any) {
    error.value = `Failed to fetch clients. Session may be expired. (${err.message})`;
  } finally {
    isLoading.value = false;
  }
};

onMounted(fetchClients);
</script>

<template>
  <div class="card">
    <h1>Protected Clients List</h1>
    
    <div v-if="isLoading">
      <p>Loading clients...</p>
    </div>
    
    <div v-else-if="error" class="error-box">
      <p>{{ error }}</p>
    </div>
    
    <div v-else-if="clients.length">
      <table>
        <thead>
          <tr>
            <th>Name</th>
            <th>Email</th>
            <th>ID</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="client in clients" :key="client.id">
            <td>{{ client.name }}</td>
            <td>{{ client.email }}</td>
            <td>{{ client.id }}</td>
          </tr>
        </tbody>
      </table>
    </div>
    <div v-else>
      <p>No clients found.</p>
    </div>
  </div>
</template>

<style scoped>
h1 {
  margin-top: 0;
}

.error-box {
  padding: 1rem;
  background-color: #f8d7da;
  color: #721c24;
  border: 1px solid #f5c6cb;
  border-radius: 4px;
}
</style>

