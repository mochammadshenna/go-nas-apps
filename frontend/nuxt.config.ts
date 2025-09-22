export default defineNuxtConfig({
    devtools: { enabled: true },

    modules: [
        '@pinia/nuxt',
        '@vueuse/nuxt',
        '@nuxtjs/tailwindcss'
    ],

    css: ['~/assets/css/main.css'],

    runtimeConfig: {
        public: {
            apiBase: process.env.API_BASE_URL || '/api'
        }
    },

    // Server-side proxy for API calls
    vite: {
        server: {
            proxy: {
                '/api': {
                    target: process.env.BACKEND_URL || 'http://localhost:8080',
                    changeOrigin: true,
                    rewrite: (path) => path.replace(/^\/api/, '')
                }
            }
        }
    },

    // Production proxy using Nitro
    nitro: {
        devProxy: {
            '/api': {
                target: process.env.BACKEND_URL || 'http://localhost:8080',
                changeOrigin: true
            }
        }
    },

    app: {
        head: {
            title: 'Go-NAS-Apps',
            meta: [
                { charset: 'utf-8' },
                { name: 'viewport', content: 'width=device-width, initial-scale=1' }
            ],
            link: [
                { rel: 'icon', type: 'image/x-icon', href: '/favicon.ico' }
            ]
        }
    },

    compatibilityDate: '2024-04-03'
})
