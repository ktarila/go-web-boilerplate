import { defineConfig, devices } from '@playwright/test'

/**
 * The real binary, as `make e2e` builds it, with its own port and database.
 * The services are the local ones, from `make up`.
 */
const url = 'http://localhost:8095'
export const env = {
  APP_ENV: 'dev',
  APP_ADDR: ':8095',
  APP_BASE_URL: url,
  APP_DATABASE_URL:
    'postgres://app:app@127.0.0.1:5440/app_e2e?sslmode=disable&options=-c%20statement_timeout%3D10s',
  APP_S3_ENDPOINT: '127.0.0.1:9040',
  APP_S3_BUCKET: 'app',
  APP_S3_ACCESS_KEY: 'appaccess',
  APP_S3_SECRET_KEY: 'appsecret',
  APP_S3_USE_SSL: 'false',
  APP_SMTP_HOST: '127.0.0.1',
  APP_SMTP_PORT: '1040',
  APP_SMTP_FROM: 'Boilerplate <no-reply@localhost>',
  APP_SECRET: 'only-for-the-browser-tests-not-a-secret',
}

export default defineConfig({
  testDir: './e2e',
  fullyParallel: true,
  forbidOnly: !!process.env.CI,
  reporter: 'list',
  use: { baseURL: url, trace: 'retain-on-failure' },
  webServer: {
    command:
      './bin/app db:reset --yes && ./bin/app db:seed && ./bin/app serve --migrate 2> bin/e2e.log',
    cwd: '..',
    env,
    url: `${url}/healthz`,
    reuseExistingServer: false,
  },
  projects: [
    { name: 'desktop', use: { ...devices['Desktop Chrome'] } },
    { name: 'phone', use: { ...devices['Pixel 7'] } },
  ],
})
