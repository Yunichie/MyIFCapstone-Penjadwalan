import type { RouteObject } from 'react-router'
import { ErrorPage } from '@/pages/ErrorPage'
import { Forbidden } from '@/pages/Forbidden'
import { Home } from '@/pages/Home'
import { NotFound } from '@/pages/NotFound'
import { DefenseTypes } from '@/pages/defense-types/DefenseTypes'
import { GroupAvailability } from '@/pages/groups/GroupAvailability'
import { Groups } from '@/pages/groups/Groups'
import { UnscheduledGroups } from '@/pages/groups/UnscheduledGroups'
import { Import } from '@/pages/imports/Import'
import { RoomAvailability } from '@/pages/rooms/RoomAvailability'
import { Rooms } from '@/pages/rooms/Rooms'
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
                  { path: 'impor', element: <Import /> },
                  { path: 'kelompok', element: <Groups /> },
                  { path: 'kelompok/belum-terjadwal', element: <UnscheduledGroups /> },
                  { path: 'kelompok/:kode/ketersediaan', element: <GroupAvailability /> },
                  { path: 'ruang', element: <Rooms /> },
                  { path: 'ruang/:kode/ketersediaan', element: <RoomAvailability /> },
                  { path: 'jenis-sidang', element: <DefenseTypes /> },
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