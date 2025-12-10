const { defineConfig } = require('@vue/cli-service')
const fs = require('fs')
const path = require('path')
module.exports = defineConfig({
  transpileDependencies: true,
  lintOnSave: false,
  devServer: (() => {
    const cfg = {
      host: '0.0.0.0',
      // bind dev server to 8080 for frontend during development
      port: 8080,
    }

    // 尝试在只有证书确实存在时才加载 https 配置，避免在构建或环境无证书时抛错
    try {
      const certPath = '/etc/ssl/certs/server.crt'
      const keyPath = '/etc/ssl/private/server.key'
      if (fs.existsSync(certPath) && fs.existsSync(keyPath)) {
        cfg.https = {
          cert: fs.readFileSync(certPath),
          key: fs.readFileSync(keyPath),
        }
      } else {
        // 在本地开发没有全局证书时，可改为使用普通 http 或替换为项目内证书
        cfg.https = false
      }
    } catch (e) {
      cfg.https = false
    }

    return cfg
  })()
  // devServer: {
  //   host: '0.0.0.0',
  //   // 端口设为常见的开发用端口，避免与服务器默认的 HTTPS 端口冲突
  //   port: 8080,
  // }
})
