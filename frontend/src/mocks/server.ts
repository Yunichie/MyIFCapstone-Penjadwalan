// src/mocks/server.ts — untuk Vitest + React Testing Library
import { setupServer } from 'msw/node'
import { handlers } from './handlers'

export const server = setupServer(...handlers)