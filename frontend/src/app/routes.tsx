import type { RouteObject } from 'react-router'
import { ErrorPage } from '@/pages/ErrorPage'
import { Forbidden } from '@/pages/Forbidden'
import { Home } from '@/pages/Home'
import { NotFound } from '@/pages/NotFound'
import { ChangePassword } from '@/pages/auth/ChangePassword'
import { Login } from '@/pages/auth/Login'
import { AuthLayout } from './AuthLayout'
import { GuestOnly, RequireAuth } from './guards'
import { MainLayout } from './MainLayout'
import { Root } from './Root'

/**
 * Route tree (FE-03). Used by createHashRouter in main.tsx and by
 * createMemoryRouter in tests. Feature routes go inside MainLayout,
 * wrapped in RequireRole per the screen map, for example:
 *   { element: <RequireRole roles={['koordinator']} />, children: [{ path: 'ruang', element: <Rooms /> }] }
 */
export const routes: RouteObject[] = [
  {
    path: '/',
    element: <Root />,
    errorElement: <ErrorPage />,
    children: [
      {
        element: <AuthLayout />,
        children: [
          {
            element: <GuestOnly />,
            children: [{ path: 'auth/masuk', element: <Login /> }],
          },
          {
            element: <RequireAuth />,
            children: [{ path: 'auth/ganti-sandi', element: <ChangePassword /> }],
          },
        ],
      },
      {
        element: <RequireAuth />,
        children: [
          {
            element: <MainLayout />,
            children: [
              { index: true, element: <Home /> },
              { path: 'tidak-berhak', element: <Forbidden /> },
            ],
          },
        ],
      },
      { path: '*', element: <NotFound /> },
    ],
  },
]