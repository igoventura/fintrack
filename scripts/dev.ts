#!/usr/bin/env bun
/**
 * Cross-platform local dev runner for Fintrack.
 *
 * Usage (via mise tasks): `mise run dev`, `mise run dev:docker`, `mise run stop`.
 *
 * Host-native mode starts the local Supabase stack, then `go run` and Vite with
 * the .env values rewritten for host processes (Supabase's Docker hostnames
 * become 127.0.0.1). Docker mode starts Supabase and then `docker compose`.
 */
import { copyFileSync, existsSync, readFileSync, writeFileSync } from 'node:fs'
import { join } from 'node:path'

const root = join(import.meta.dir, '..')
const envPath = join(root, '.env')
const envExamplePath = join(root, '.env.example')

type Mode = 'dev' | 'docker' | 'stop' | 'db-start' | 'db-stop' | 'env-init' | 'backend' | 'frontend'

interface Options {
  mode: Mode
  noSupabase: boolean
}

type Env = Record<string, string | undefined>
type Child = ReturnType<typeof Bun.spawn>

function messageOf(error: unknown): string {
  return error instanceof Error ? error.message : String(error)
}

function printHelp(): void {
  console.log(`Fintrack local dev runner

Usage: bun scripts/dev.ts [option]

  (no option)        Supabase + Go API + Vite (host-native, hot reload)
  --docker           Supabase + docker compose stack
  --backend-only     Only the Go API (Supabase still starts unless --no-supabase)
  --frontend-only    Only the Vite dev server
  --db-start         Start local Supabase only
  --db-stop          Stop local Supabase only
  --env-init         Create .env from .env.example and fill the publishable key
  --stop             Stop docker compose and local Supabase
  --no-supabase      Do not start Supabase first
  --help             Show this help`)
}

function parseArgs(args: string[]): Options {
  let mode: Mode = 'dev'
  let noSupabase = false

  for (const arg of args) {
    switch (arg) {
      case '--docker':
        mode = 'docker'
        break
      case '--backend-only':
        mode = 'backend'
        break
      case '--frontend-only':
        mode = 'frontend'
        break
      case '--db-start':
        mode = 'db-start'
        break
      case '--db-stop':
        mode = 'db-stop'
        break
      case '--env-init':
        mode = 'env-init'
        break
      case '--stop':
        mode = 'stop'
        break
      case '--no-supabase':
        noSupabase = true
        break
      case '--help':
      case '-h':
        printHelp()
        process.exit(0)
        break
      default:
        console.error(`Unknown option: ${arg}`)
        printHelp()
        process.exit(2)
    }
  }

  return { mode, noSupabase }
}

function parseDotenv(text: string): Record<string, string> {
  const values: Record<string, string> = {}

  for (const rawLine of text.split(/\r?\n/)) {
    const line = rawLine.trim()
    if (!line || line.startsWith('#')) continue

    const withoutExport = line.startsWith('export ') ? line.slice(7).trim() : line
    const separator = withoutExport.indexOf('=')
    if (separator < 0) continue

    const key = withoutExport.slice(0, separator).trim()
    let value = withoutExport.slice(separator + 1).trim()
    if (
      (value.startsWith('"') && value.endsWith('"')) ||
      (value.startsWith("'") && value.endsWith("'"))
    ) {
      value = value.slice(1, -1)
    }
    values[key] = value
  }

  return values
}

function readEnvFile(): Record<string, string> {
  return parseDotenv(readFileSync(envPath, 'utf8'))
}

function ensureEnvFile(): void {
  if (existsSync(envPath)) return
  copyFileSync(envExamplePath, envPath)
  console.log('[dev] created .env from .env.example')
}

function localizeHost(url: string | undefined): string | undefined {
  return url?.replaceAll('host.docker.internal', '127.0.0.1')
}

function supabaseStartArgs(): string[] {
  const args = ['supabase', 'start']
  // The Rancher Desktop 2 VM cannot mount Studio's Windows-side snippets bind.
  if (process.platform === 'win32') args.push('-x', 'studio')
  return args
}

async function runForeground(
  cmd: string[],
  options: { cwd?: string; env?: Env } = {},
): Promise<number> {
  try {
    const proc = Bun.spawn(cmd, {
      cwd: options.cwd ?? root,
      env: options.env ?? process.env,
      stdin: 'inherit',
      stdout: 'inherit',
      stderr: 'inherit',
    })
    return await proc.exited
  } catch (error) {
    console.error(`[dev] could not run ${cmd.join(' ')}: ${messageOf(error)}`)
    return 1
  }
}

async function capture(cmd: string[]): Promise<{ code: number; stdout: string }> {
  try {
    const proc = Bun.spawn(cmd, {
      cwd: root,
      stdin: 'ignore',
      stdout: 'pipe',
      stderr: 'ignore',
    })
    const [stdout, code] = await Promise.all([new Response(proc.stdout).text(), proc.exited])
    return { code, stdout }
  } catch {
    return { code: 1, stdout: '' }
  }
}

async function startSupabase(): Promise<void> {
  console.log('[dev] starting local Supabase (Postgres + Auth)…')
  const code = await runForeground(supabaseStartArgs())
  if (code !== 0) throw new Error('supabase start failed')
}

async function readPublishableKeyFromStatus(): Promise<string | undefined> {
  const { code, stdout } = await capture(['supabase', 'status', '-o', 'env'])
  if (code !== 0) return undefined
  const status = parseDotenv(stdout)
  return status.PUBLISHABLE_KEY || status.ANON_KEY
}

async function ensurePublishableKey(): Promise<string> {
  const current = readEnvFile().VITE_SUPABASE_PUBLISHABLE_KEY
  if (current) return current

  const key = await readPublishableKeyFromStatus()
  if (!key) {
    throw new Error(
      'VITE_SUPABASE_PUBLISHABLE_KEY is empty and could not be read from `supabase status`.\n' +
        'Start Supabase with `mise run db:start`, then run `mise run env:init`.',
    )
  }

  const text = readFileSync(envPath, 'utf8')
  const line = `VITE_SUPABASE_PUBLISHABLE_KEY=${key}`
  const next = /^VITE_SUPABASE_PUBLISHABLE_KEY=.*$/m.test(text)
    ? text.replace(/^VITE_SUPABASE_PUBLISHABLE_KEY=.*$/m, line)
    : `${text.trimEnd()}\n${line}\n`
  writeFileSync(envPath, next)
  console.log('[dev] filled VITE_SUPABASE_PUBLISHABLE_KEY in .env from local Supabase')
  return key
}

interface DevEnv {
  backend: Env
  frontend: Env
  port: string
  frontendPort: string
}

function buildDevEnv(): DevEnv {
  const dotenv = readEnvFile()
  // Process env wins over .env, so shell overrides still work.
  const base: Env = { ...dotenv, ...process.env }

  const port = base.PORT || '8080'
  const frontendPort = base.FRONTEND_PORT || '5173'

  const databaseUrl = localizeHost(base.DATABASE_URL)
  if (!databaseUrl) {
    throw new Error('DATABASE_URL is missing from .env; run `mise run env:init`.')
  }

  const supabaseUrl = localizeHost(base.SUPABASE_URL) || 'http://127.0.0.1:54321'
  const viteSupabaseUrl = localizeHost(base.VITE_SUPABASE_URL) || 'http://127.0.0.1:54321'
  const viteKey = base.VITE_SUPABASE_PUBLISHABLE_KEY
  if (!viteKey) {
    throw new Error('VITE_SUPABASE_PUBLISHABLE_KEY is empty; run `mise run env:init`.')
  }

  return {
    port,
    frontendPort,
    backend: {
      ...base,
      DATABASE_URL: databaseUrl,
      SUPABASE_URL: supabaseUrl,
      SUPABASE_JWT_ISSUER: base.SUPABASE_JWT_ISSUER || 'http://127.0.0.1:54321/auth/v1',
      PORT: port,
    },
    frontend: {
      ...base,
      VITE_SUPABASE_URL: viteSupabaseUrl,
      VITE_SUPABASE_PUBLISHABLE_KEY: viteKey,
      VITE_BACKEND_ORIGIN: base.VITE_BACKEND_ORIGIN || `http://localhost:${port}`,
    },
  }
}

const children: Child[] = []
let stopping = false

function startChild(name: string, cmd: string[], cwd: string, env: Env): Child {
  const proc = Bun.spawn(cmd, {
    cwd,
    env,
    stdin: 'inherit',
    stdout: 'inherit',
    stderr: 'inherit',
  })
  children.push(proc)
  console.log(`[dev] ${name} started (pid ${proc.pid})`)
  return proc
}

async function shutdown(code: number): Promise<void> {
  if (stopping) return
  stopping = true
  console.log('\n[dev] stopping app processes…')
  for (const child of children) {
    try {
      child.kill()
    } catch {
      // Already exited.
    }
  }
  await new Promise((resolve) => setTimeout(resolve, 250))
  process.exit(code)
}

async function runSupervised(mode: 'dev' | 'backend' | 'frontend'): Promise<number> {
  const env = buildDevEnv()
  const backend = join(root, 'backend')
  const frontend = join(root, 'frontend')

  if (mode === 'backend') {
    const proc = startChild('backend', ['go', 'run', './cmd/server'], backend, env.backend)
    const code = await proc.exited
    return stopping ? 0 : (code ?? 0)
  }

  if (mode === 'frontend') {
    const proc = startChild(
      'frontend',
      ['bun', 'run', 'dev', '--host', 'localhost', '--port', env.frontendPort],
      frontend,
      env.frontend,
    )
    const code = await proc.exited
    return stopping ? 0 : (code ?? 0)
  }

  const procs = [
    {
      name: 'backend',
      proc: startChild('backend', ['go', 'run', './cmd/server'], backend, env.backend),
    },
    {
      name: 'frontend',
      proc: startChild(
        'frontend',
        ['bun', 'run', 'dev', '--host', 'localhost', '--port', env.frontendPort],
        frontend,
        env.frontend,
      ),
    },
  ]

  console.log('')
  console.log(`[dev] frontend  http://localhost:${env.frontendPort}`)
  console.log(`[dev] API       http://localhost:${env.port}/health`)
  console.log('[dev] Supabase  http://127.0.0.1:54321')
  console.log('[dev] press Ctrl+C to stop the app (Supabase stays up; `mise run stop` stops it)')
  console.log('')

  const first = await Promise.race(
    procs.map((item) => item.proc.exited.then((code) => ({ name: item.name, code: code ?? 0 }))),
  )
  if (stopping) return 0

  // Ctrl+C on Windows is delivered to every console process, so both children
  // can exit almost together. Treat that as a normal stop, not a crash.
  await new Promise((resolve) => setTimeout(resolve, 500))
  if (procs.every((item) => item.proc.exitCode !== null)) {
    console.log('[dev] app processes stopped')
    return 0
  }

  console.error(`[dev] ${first.name} exited with code ${first.code}; stopping the other process`)
  await shutdown(first.code)
  return first.code
}

async function main(): Promise<number> {
  const options = parseArgs(process.argv.slice(2))

  if (options.mode === 'stop') {
    console.log('[dev] stopping docker compose…')
    await runForeground(['docker', 'compose', 'down'])
    console.log('[dev] stopping local Supabase…')
    await runForeground(['supabase', 'stop'])
    return 0
  }

  if (options.mode === 'db-stop') {
    return runForeground(['supabase', 'stop'])
  }

  ensureEnvFile()

  if (options.mode === 'db-start') {
    await startSupabase()
    return 0
  }

  if (options.mode === 'env-init') {
    if (!options.noSupabase) await startSupabase()
    await ensurePublishableKey()
    console.log('[dev] .env is ready')
    return 0
  }

  if (!options.noSupabase) await startSupabase()
  await ensurePublishableKey()

  if (options.mode === 'docker') {
    const dotenv = readEnvFile()
    const code = await runForeground(['docker', 'compose', 'up', '--build'], {
      cwd: root,
      env: { ...dotenv, ...process.env },
    })
    return code
  }

  return runSupervised(options.mode)
}

process.on('SIGINT', () => {
  void shutdown(0)
})
process.on('SIGTERM', () => {
  void shutdown(0)
})

main()
  .then((code) => {
    process.exit(code)
  })
  .catch((error: unknown) => {
    console.error(`[dev] ${messageOf(error)}`)
    process.exit(1)
  })
