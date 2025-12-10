<template>
  <div class="oauth-redirect" style="padding: 24px; text-align:center;">
    <h3>正在处理登录结果…</h3>
    <p v-if="message">{{ message }}</p>
  </div>
</template>

<script>
import { onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { useStore } from 'vuex'
import axios from 'axios'
import { ElMessage } from 'element-plus'

export default {
  name: 'OAuthRedirect',
  setup () {
    const store = useStore()
    const router = useRouter()
    const message = ref('')

    // This page expects the backend to redirect to a front-end URL like
    // /oauth-redirect?uuid=...&email=... OR /oauth-redirect?token=...
    // If your backend instead returns JSON directly on its callback, adjust
    // the backend to redirect here with necessary params (recommended).
    onMounted(async () => {
      const params = new URLSearchParams(window.location.search)
      // try token first
      const token = params.get('token')
      if (token) {
        // if your backend issues a token, exchange it for user info or store it
        // store token in session/local as needed (example below keeps it simple)
        // TODO: customize according to your auth strategy
        sessionStorage.setItem('auth_token', token)
        message.value = '登录成功，正在跳转...'
        // optionally fetch user info if backend provides an endpoint
        try {
          const resp = await axios.post(store.state.backendUrl + '/getUserInfo', { uuid: params.get('uuid') })
          if (resp.data && resp.data.code === 200) {
            store.commit('setUserInfo', resp.data.data)
          }
        } catch (e) {
          // ignore
        }
        setTimeout(() => router.push('/chat/sessionList'), 800)
        return
      }

      // fallback: if backend included user fields in query, use them
      const uuid = params.get('uuid')
      const email = params.get('email')
      const nickname = params.get('nickname')
      const avatar = params.get('avatar')
      if (uuid) {
        const user = {
          uuid: uuid,
          email: email || '',
          nickname: nickname || '',
          avatar: avatar || '',
        }
        store.commit('setUserInfo', user)
        ElMessage.success('登录成功')
        router.push('/chat/sessionList')
        return
      }

      // otherwise, show instruction
      message.value = '无法从回调中解析登录信息，请检查后端回调（建议后端重定向到本页并带上 token 或 user info 作为查询参数）'
    })

    return { message }
  }
}
</script>

<style scoped>
.oauth-redirect h3 { margin-bottom: 12px }
</style>
