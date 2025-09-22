// Simple test to check API connectivity
const API_BASE = 'http://localhost:8080/api'

async function testAPI() {
    try {
        // Test health endpoint
        const healthResponse = await fetch(`${API_BASE}/health`)
        console.log('Health check:', await healthResponse.json())

        // Test system stats (if auth is required, this will fail)
        try {
            const statsResponse = await fetch(`${API_BASE}/v1/system/stats`)
            console.log('System stats:', await statsResponse.json())
        } catch (error) {
            console.log('System stats requires auth:', error.message)
        }

    } catch (error) {
        console.error('API connection failed:', error.message)
    }
}

testAPI()
