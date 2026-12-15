import type { RouteObject } from 'react-router'
import { ErrorPage } from '@/pages/ErrorPage'
import { Forbidden } from '@/pages/Forbidden'
import { Home } from '@/pages/Home'
import { NotFound } from '@/pages/NotFound'
import { UnscheduledGroups } from '@/pages/groups/UnscheduledGroups'
import { Calendar } from '@/pages/schedules/Calendar'
import { NewSchedule } from '@/pages/schedules/NewSchedule'
import { ChangePassword } from '@/pages/auth/ChangePassword'
import { Login } from '@/pages/auth/Login'
import { AuthLayout } from './AuthLayout'
import { GuestOnly, RequireAuth, RequireRole } from './guards'
import { MainLayout } from './MainLayout'
import { Root } from './Root'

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
              {
                element: <RequireRole roles={['koordinator']} />,
                children: [
                  { path: 'kelompok/belum-terjadwal', element: <UnscheduledGroups /> },
                  { path: 'jadwal', element: <Calendar /> },
                  { path: 'jadwal/baru', element: <NewSchedule /> },
                ],
              }
            ],
          },
        ],
      },
      { path: '*', element: <NotFound /> },
    ],
  },
]