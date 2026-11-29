import type { IconName } from '@/components/ui/icons'

export type AppNotification = {
  id: number
  title: string
  message: string
  time: string
  icon: IconName
  unread: boolean
}
