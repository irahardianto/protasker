<template>
  <div class="min-h-screen flex items-center justify-center relative overflow-hidden">
    <!-- Background Decor -->
    <div class="absolute inset-0 pointer-events-none">
        <div class="absolute top-0 left-0 w-full h-px bg-gradient-to-r from-transparent via-cyan-900/50 to-transparent"></div>
        <div class="absolute bottom-0 left-0 w-full h-px bg-gradient-to-r from-transparent via-cyan-900/50 to-transparent"></div>
    </div>

    <div class="w-full max-w-md p-8 relative z-10">
      <div class="border border-cyan-900/50 bg-[#0a0a0a]/90 backdrop-blur-sm p-8 relative group">
        <!-- Corner Accents -->
        <div class="absolute -top-1 -left-1 w-3 h-3 border-t border-l border-cyan-500 transition-all duration-300 group-hover:w-16 group-hover:h-16"></div>
        <div class="absolute -bottom-1 -right-1 w-3 h-3 border-b border-r border-cyan-500 transition-all duration-300 group-hover:w-16 group-hover:h-16"></div>
        
        <h1 class="font-['Teko'] text-4xl uppercase tracking-widest text-cyan-400 mb-2">Register</h1>
        <p class="font-['Barlow'] text-gray-500 text-sm mb-8 tracking-wide">CREATE NEW OPERATOR PROFILE</p>

        <form @submit.prevent="handleRegister" class="space-y-6">
          <div class="space-y-1">
            <label class="font-['Teko'] text-lg text-cyan-700 uppercase tracking-wider block">Full Designation</label>
            <input 
              v-model="name" 
              type="text" 
              required
              class="w-full bg-[#0f0f0f] border border-gray-800 text-gray-200 px-4 py-3 focus:outline-none focus:border-cyan-500/50 focus:bg-[#151515] transition-colors font-['Barlow'] tracking-wide placeholder-gray-700"
              placeholder="John Doe"
            />
          </div>

          <div class="space-y-1">
            <label class="font-['Teko'] text-lg text-cyan-700 uppercase tracking-wider block">Email Protocol</label>
            <input 
              v-model="email" 
              type="email" 
              required
              class="w-full bg-[#0f0f0f] border border-gray-800 text-gray-200 px-4 py-3 focus:outline-none focus:border-cyan-500/50 focus:bg-[#151515] transition-colors font-['Barlow'] tracking-wide placeholder-gray-700"
              placeholder="user@system.local"
            />
          </div>

          <div class="space-y-1">
            <label class="font-['Teko'] text-lg text-cyan-700 uppercase tracking-wider block">Access Key</label>
            <input 
              v-model="password" 
              type="password" 
              required
              class="w-full bg-[#0f0f0f] border border-gray-800 text-gray-200 px-4 py-3 focus:outline-none focus:border-cyan-500/50 focus:bg-[#151515] transition-colors font-['Barlow'] tracking-wide placeholder-gray-700"
              placeholder="••••••••"
            />
          </div>

          <button 
            type="submit" 
            :disabled="loading"
            class="w-full bg-cyan-900/20 border border-cyan-800 text-cyan-400 py-3 font-['Teko'] text-xl uppercase tracking-[0.2em] hover:bg-cyan-500 hover:text-black hover:border-cyan-400 transition-all duration-300 relative overflow-hidden disabled:opacity-50 disabled:cursor-not-allowed group/btn"
          >
            <span class="relative z-10">Establish Profile</span>
            <div class="absolute inset-0 bg-cyan-500/20 translate-y-full group-hover/btn:translate-y-0 transition-transform duration-300"></div>
          </button>
        </form>

        <div class="mt-6 text-center">
            <RouterLink to="/login" class="font-['Barlow'] text-xs text-gray-600 hover:text-cyan-400 uppercase tracking-widest transition-colors">
                [ Return to Login ]
            </RouterLink>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { register } from '@/features/auth/api/auth.api'

const router = useRouter()
const name = ref('')
const email = ref('')
const password = ref('')
const loading = ref(false)

async function handleRegister() {
  loading.value = true
  try {
      await register(email.value, password.value, name.value)
      router.push('/login')
  } catch {
      alert('Registration Failed')
  } finally {
      loading.value = false
  }
}
</script>
