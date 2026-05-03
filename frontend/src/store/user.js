import { defineStore } from 'pinia'
import { getToken, setToken, removeToken } from '@/utils/auth'
import { login, logout, getAdminInfo } from '@/api/admin'

export const useUserStore = defineStore('user', {
  state: () => ({
    token: getToken() || '',
    userInfo: null
  }),

  getters: {
    isLoggedIn: (state) => !!state.token,
    username: (state) => state.userInfo?.username || '',
    nickname: (state) => state.userInfo?.nickname || ''
  },

  actions: {
    async login(username, password) {
      try {
        const res = await login({ username, password })
        this.token = res.data.token
        setToken(res.data.token)
        return res
      } catch (error) {
        throw error
      }
    },

    async getUserInfo() {
      try {
        const res = await getAdminInfo()
        this.userInfo = res.data
        return res
      } catch (error) {
        throw error
      }
    },

    async logout() {
      try {
        await logout()
      } catch (error) {
        console.log('退出登录API调用失败，但仍清理本地状态')
      } finally {
        this.token = ''
        this.userInfo = null
        removeToken()
      }
    },

    resetToken() {
      this.token = ''
      this.userInfo = null
      removeToken()
    }
  }
})
