<script setup lang="ts">
import { h, computed } from 'vue';
import { NDropdown, NAvatar, NText, NIcon } from 'naive-ui';
import { useAuthStore } from '@/stores/auth';
import { 
  PersonOutline as ProfileIcon, 
  LogOutOutline as LogoutIcon,
  BusinessOutline as OrgIcon,
  ChevronDownOutline as ArrowIcon
} from '@vicons/ionicons5';
import { useRouter } from 'vue-router';

const authStore = useAuthStore();
const router = useRouter();

// Helper to render icons with a minimalist touch and fixed width for alignment
function renderIcon(icon: any) {
  return () => h(
    'div',
    { class: 'flex items-center justify-center w-6 h-6 mr-3 text-gray-400' }, // Fixed width container
    [h(NIcon, { size: 18 }, { default: () => h(icon) })]
  );
}

// Generate a soft, elegant pastel gradient
const getGradient = (name: string) => {
  const gradients = [
    'linear-gradient(135deg, #E0C3FC 0%, #8EC5FC 100%)', // Soft Lavender to Blue
    'linear-gradient(135deg, #a8edea 0%, #fed6e3 100%)', // Mint to Pink
    'linear-gradient(135deg, #e6e9f0 0%, #eef1f5 100%)', // Subtle Grey (Titanium)
    'linear-gradient(135deg, #accbee 0%, #e7f0fd 100%)', // Baby Blue
    'linear-gradient(135deg, #d299c2 0%, #fef9d7 100%)', // Soft Plum to Yellow
  ];
  
  let hash = 0;
  for (let i = 0; i < name.length; i++) {
    hash = name.charCodeAt(i) + ((hash << 5) - hash);
  }
  
  const index = Math.abs(hash) % gradients.length;
  return gradients[index];
};

// Computed User Name Display
const displayedName = computed(() => {
  const user = authStore.user;
  if (user?.first_name && user?.last_name) {
    return `${user.first_name} ${user.last_name}`;
  }
  return user?.name || 'Usuario';
});

const displayedEmail = computed(() => authStore.user?.email || 'email@example.com');

// Dropdown Options - Minimalist & Elegant
const options = computed(() => [
  {
    key: 'header',
    type: 'render',
    render: () => {
      // Clean, centered header without heavy backgrounds
      // Added min-w-[280px] to force a wider, more premium dropdown
      return h(
        'div',
        { class: 'min-w-[280px] px-5 py-4 flex flex-col items-start border-b border-gray-100/50 mb-1 select-none' },
        [
           h('span', { class: 'text-[10px] uppercase tracking-widest text-gray-400 font-bold mb-1.5' }, 'SESIÓN ACTUAL'),
           h(NText, { class: 'text-sm font-semibold text-gray-800' }, { default: () => displayedName.value }),
           h(NText, { class: 'text-xs text-gray-400 mt-0.5 font-light' }, { default: () => displayedEmail.value })
        ]
      );
    }
  },
  {
    label: 'Mi Perfil',
    key: 'profile',
    icon: renderIcon(ProfileIcon),
    props: {
        class: 'hover:bg-gray-50/80 transition-colors my-1 mx-1.5 rounded-lg flex items-center',
        style: 'padding: 10px 14px; font-weight: 500; font-size: 13px; color: #4b5563;'
    }
  },
  {
    label: 'Organización',
    key: 'organization',
    icon: renderIcon(OrgIcon),
    props: {
        class: 'hover:bg-gray-50/80 transition-colors my-1 mx-1.5 rounded-lg flex items-center',
        style: 'padding: 10px 14px; font-weight: 500; font-size: 13px; color: #4b5563;'
    }
  },
  {
    type: 'divider',
    key: 'd2',
    props: { style: 'margin: 6px 0; border-color: #f3f4f6;' }
  },
  {
    label: 'Cerrar Sesión',
    key: 'logout',
    icon: renderIcon(LogoutIcon),
    props: {
        class: 'hover:bg-red-50/50 transition-colors group my-1 mx-1.5 rounded-lg flex items-center',
        style: 'padding: 10px 14px; font-weight: 500; font-size: 13px; color: #ef4444;'
    }
  }
]);

const handleSelect = (key: string) => {
  if (key === 'logout') {
    authStore.logout();
  } else if (key === 'profile') {
    router.push('/settings/profile');
  } else if (key === 'organization') {
    router.push('/settings/organization');
  }
};

// Initials
const initials = computed(() => {
  const user = authStore.user;
  if (!user) return 'U';
  
  const firstName = user.first_name || '';
  const lastName = user.last_name || '';
  
  if (firstName && lastName) {
      return (firstName[0]! + lastName[0]!).toUpperCase();
  }
  
  const name = user.name || firstName || lastName || 'U';
  return name.split(' ').filter(Boolean).map((n) => n[0]).join('').toUpperCase().slice(0, 2);
});

const avatarStyle = computed(() => ({
  background: getGradient(displayedName.value),
  color: '#4a5568', // Darker text for pastel backgrounds for elegance
  fontWeight: '600',
  fontSize: '13px',
}));

</script>

<template>
  <NDropdown 
    trigger="click" 
    :options="options" 
    @select="handleSelect" 
    class="user-dropdown-menu"
    :show-arrow="false"
    placement="bottom-end"
  >
    <div class="group flex items-center cursor-pointer py-1.5 pl-1.5 pr-3 rounded-full transition-all duration-300 ease-out hover:bg-white hover:shadow-sm hover:ring-1 hover:ring-gray-100/80 active:scale-95">
      <!-- Minimalist Avatar -->
      <div class="relative flex items-center justify-center rounded-full bg-white ring-2 ring-white shadow-sm">
        <NAvatar
          round
          :style="avatarStyle"
          class="w-10 h-10 shadow-inner"
          :bordered="false"
        >
          {{ initials }}
        </NAvatar>
      </div>

      <!-- Clean Name & Meta -->
      <div class="user-info hidden sm:flex flex-col items-start ml-3 mr-2">
        <span class="text-[13px] font-semibold text-gray-700 leading-none group-hover:text-gray-900 transition-colors">
            {{ displayedName }}
        </span>
        <span class="text-[11px] text-gray-400 mt-1 leading-none font-medium">
             {{ authStore.user?.roles?.[0] || 'Miembro' }}
        </span>
      </div>
      
      <!-- Subtle Chevron -->
      <NIcon size="14" class="text-gray-300 group-hover:text-gray-500 transition-all duration-300 transform group-hover:rotate-180 ml-1">
             <ArrowIcon />
      </NIcon>
    </div>
  </NDropdown>
</template>
