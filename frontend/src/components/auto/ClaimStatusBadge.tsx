import { useI18nStore } from '../../stores/i18nStore'
import type { AutoClaimStatus } from '../../types'
import { claimStatusTone, type ClaimStatusTone } from '../../utils/autoClaim'

const toneClasses: Record<ClaimStatusTone, string> = {
  info: 'bg-info/10 text-info',
  success: 'bg-success/10 text-success',
  danger: 'bg-danger/10 text-danger',
}

export default function ClaimStatusBadge({ status, compact = false }: { status: AutoClaimStatus; compact?: boolean }) {
  const { t } = useI18nStore()
  return (
    <span
      className={`inline-flex items-center gap-1 rounded-full font-semibold ${toneClasses[claimStatusTone(status)]} ${
        compact ? 'px-2 py-0.5 text-[11px]' : 'px-2.5 py-1 text-xs'
      }`}
    >
      {t(`autos.claims.status.${status}`)}
    </span>
  )
}
