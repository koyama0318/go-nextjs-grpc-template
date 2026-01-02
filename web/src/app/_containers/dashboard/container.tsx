import { DashboardPresentational } from './presentational'

type DashboardContainerProps = {
  healthStatus: string
}

export function DashboardContainer({ healthStatus }: DashboardContainerProps) {
  return <DashboardPresentational healthStatus={healthStatus} />
}
