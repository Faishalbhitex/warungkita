//@stores:auth-store-begin
import { create } from 'zustand'
import { authApi } from '@/services/api'
import { User, LoginRequest, RegisterRequest, LoginResponse } from '@/types'

interface AuthState {
  isAuthenticated: boolean
  user: User | null
  access_token: string | null
  refresh_token: string | null
  isLoading: boolean
  error: string | null
  login: (credentials: LoginRequest) => Promise<void>
  register: (data: RegisterRequest) => Promise<void>
  logout: () => Promise<void>
  getProfile: () => Promise<void>
  clearError: () => void
  setTokens: (access: string, refresh: string) => void
  setUser: (user: User) => void
}

export const useAuthStore = create<AuthState>((set, get) => ({
  isAuthenticated: !!localStorage.getItem('access_token'),
  user: null,
  access_token: localStorage.getItem('access_token'),
  refresh_token: localStorage.getItem('refresh_token'),
  isLoading: false,
  error: null,

  setTokens: (access: string, refresh: string) => {
    localStorage.setItem('access_token', access)
    localStorage.setItem('refresh_token', refresh)
    set({ access_token: access, refresh_token: refresh, isAuthenticated: true })
  },

  setUser: (user: User) => {
    set({ user })
  },

  clearError: () => set({ error: null }),

  login: async (credentials: LoginRequest) => {
    set({ isLoading: true, error: null })
    try {
      const response = await authApi.login(credentials)
      const { access_token, refresh_token, user } = response.data.data as LoginResponse
      get().setTokens(access_token, refresh_token)
      get().setUser(user)
      set({ isAuthenticated: true, isLoading: false })
    } catch (err: any) {
      const message = err.response?.data?.error || 'Login failed'
      set({ error: message, isLoading: false, isAuthenticated: false, user: null })
      throw err // Re-throw to allow component to catch
    }
  },

  register: async (data: RegisterRequest) => {
    set({ isLoading: true, error: null })
    try {
      const response = await authApi.register(data)
      set({ isLoading: false })
      return response.data // Optionally return data if needed
    } catch (err: any) {
      const message = err.response?.data?.error || 'Registration failed'
      set({ error: message, isLoading: false })
      throw err
    }
  },

  logout: async () => {
    set({ isLoading: true, error: null })
    try {
      const refreshToken = get().refresh_token
      if (refreshToken) {
        await authApi.logout(refreshToken)
      }
    } catch (err) {
      console.error('Logout API call failed:', err)
      // Do not re-throw, as we still want to clear local state
    } finally {
      localStorage.removeItem('access_token')
      localStorage.removeItem('refresh_token')
      set({ 
        isAuthenticated: false, 
        user: null, 
        access_token: null, 
        refresh_token: null, 
        isLoading: false 
      })
    }
  },

  getProfile: async () => {
    set({ isLoading: true, error: null })
    try {
      const response = await authApi.getProfile()
      set({ user: response.data.data as User, isAuthenticated: true, isLoading: false })
    } catch (err: any) {
      console.error('Failed to fetch profile:', err)
      // If profile fetch fails, likely token is invalid or expired
      localStorage.removeItem('access_token')
      localStorage.removeItem('refresh_token')
      set({ 
        isAuthenticated: false, 
        user: null, 
        access_token: null, 
        refresh_token: null, 
        isLoading: false 
      })
    }
  },
}))
//@stores:auth-store-end
