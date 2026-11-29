import { useCallback, useEffect, useState } from 'react'
import { useNavigate, useParams, useSearchParams } from 'react-router-dom'
import { useI18nStore } from '../stores/i18nStore'
import { usePageTitle } from '../hooks/usePageTitle'
import { useToast } from '../components/Toast'
import { api } from '../api'
import { Icon } from '../components/Icons'
import CardMenu from '../components/CardMenu'
import CreateMenu from '../components/CreateMenu'
import Tabs from '../components/Tabs'
import DeleteModal from '../components/DeleteModal'
import LoadingSpinner from '../components/LoadingSpinner'
import { bankAccountTypeLabel } from '../utils/bank'
import { countryName } from '../constants/countries'
import CreditCardsTab from '../modules/bank/creditcard/components/CreditCardsTab'
import type { Bank, BankAccount } from '../types'

export default function BankDetailPage() {
  const { id } = useParams()
  const navigate = useNavigate()
  const [searchParams, setSearchParams] = useSearchParams()
  const tab = searchParams.get('tab') === 'tarjetas' ? 'tarjetas' : 'cuentas'
  const { t, lang } = useI18nStore()
  const { showToast } = useToast()
  const [bank, setBank] = useState<Bank | null>(null)
  const [accounts, setAccounts] = useState<BankAccount[]>([])
  const [loading, setLoading] = useState(true)
  const [deleteTarget, setDeleteTarget] = useState<BankAccount | null>(null)

  usePageTitle(bank?.name || t('banks.title'))

  const load = useCallback(async () => {
    if (!id) return
    try {
      const [bankDetail, accountList] = await Promise.all([
        api.banks.get(Number(id)),
        api.banks.accounts(Number(id)),
      ])
      setBank(bankDetail)
      setAccounts(accountList || [])
    } catch (err) {
      showToast(err instanceof Error ? err.message : t('errors.generic'), 'error')
    } finally {
      setLoading(false)
    }
  }, [id, showToast, t])

  useEffect(() => {
    load()
  }, [load])

  const handleDelete = useCallback(async () => {
    if (!deleteTarget) return
    try {
      await api.bankAccounts.delete(deleteTarget.id)
      setDeleteTarget(null)
      showToast(t('banks.account_deleted'), 'success')
      load()
    } catch (err) {
      showToast(err instanceof Error ? err.message : t('errors.generic'), 'error')
    }
  }, [deleteTarget, load, showToast, t])

  if (loading) return <LoadingSpinner />

  if (!bank) {
    return (
      <p className="text-sm text-text-secondary text-center py-10">{t('banks.empty_title')}</p>
    )
  }

  return (
    <div>
      <div className="relative bg-card rounded-ios shadow-ios p-4 sm:p-6 mb-6">
        <CardMenu
          options={[
            {
              label: t('app.edit'),
              icon: 'edit',
              onClick: () => navigate(`/bancos/edit/${bank.id}`),
            },
            {
              label: t('banks.create_account'),
              icon: 'plus',
              onClick: () => navigate(`/bancos/${bank.id}/cuentas/new`),
            },
            {
              label: t('creditCards.create'),
              icon: 'credit',
              onClick: () => navigate(`/bancos/${bank.id}/tarjetas/new`),
            },
          ]}
        />
        <div className="pr-10">
          <h2 className="text-xl sm:text-2xl font-bold">{bank.name}</h2>
          <p className="text-sm text-text-secondary mt-1">
            {bank.short_code ? `${bank.short_code} · ` : ''}
            {bank.country ? countryName(bank.country, lang) : t('banks.no_country')}
          </p>
          {bank.notes && <p className="text-sm text-text-secondary mt-1">{bank.notes}</p>}
        </div>
      </div>

      <Tabs<'cuentas' | 'tarjetas'>
        id="bank-tabs"
        ariaLabel={t('creditCards.title')}
        className="mb-4 max-w-xl"
        value={tab}
        onChange={(key) => setSearchParams({ tab: key }, { replace: true })}
        items={[
          { key: 'cuentas', label: t('creditCards.tab_accounts'), icon: 'bank' },
          { key: 'tarjetas', label: t('creditCards.tab'), icon: 'credit' },
        ]}
      />

      {tab === 'tarjetas' && <CreditCardsTab bankId={bank.id} />}

      {tab === 'cuentas' && (
        <div>
          <div className="mb-3 flex items-center justify-between gap-3">
            <h3 className="text-sm font-semibold uppercase tracking-wide text-text-secondary">
              {t('banks.accounts')}
            </h3>
            <CreateMenu
              title={t('banks.create_account')}
              options={[
                {
                  label: t('banks.create_account'),
                  icon: 'plus',
                  onClick: () => navigate(`/bancos/${bank.id}/cuentas/new`),
                },
              ]}
            />
          </div>
        {accounts.length === 0 ? (
        <div className="bg-card rounded-ios shadow-ios p-8 text-center max-w-md mx-auto mt-4">
          <div className="w-14 h-14 mx-auto mb-4 text-primary opacity-80">
            <Icon name="bank" className="w-full h-full" />
          </div>
          <h4 className="text-lg font-semibold mb-2">{t('banks.empty_accounts_title')}</h4>
          <p className="text-text-secondary">{t('banks.empty_accounts_subtitle')}</p>
        </div>
      ) : (
        <div className="grid grid-cols-1 sm:grid-cols-2 gap-3 sm:gap-4">
          {accounts.map((account) => (
            <div
              key={account.id}
              onClick={() => navigate(`/bancos/${bank.id}/cuentas/${account.id}`)}
              className="bg-card rounded-ios shadow-ios p-4 relative cursor-pointer hover:shadow-ios-lg transition-shadow"
            >
              <CardMenu
                options={[
                  {
                    label: t('app.edit'),
                    icon: 'edit',
                    onClick: () => navigate(`/bancos/${bank.id}/cuentas/${account.id}/edit`),
                  },
                  {
                    label: t('banks.transfers'),
                    icon: 'wallet',
                    onClick: () => navigate(`/bancos/${bank.id}/cuentas/${account.id}/transferencias`),
                  },
                  {
                    label: t('app.delete'),
                    icon: 'delete',
                    danger: true,
                    onClick: () => setDeleteTarget(account),
                  },
                ]}
              />
              <div className="w-10 h-10 rounded-ios bg-primary/10 text-primary flex items-center justify-center mb-3">
                <Icon name="wallet" className="w-5 h-5" />
              </div>
              <h4 className="font-semibold truncate">{account.alias}</h4>
              <p className="text-sm text-text-secondary font-mono truncate">{account.account_number}</p>
              <p className="text-sm text-text-secondary mt-1">
                {bankAccountTypeLabel(account.account_type, t)}
                {account.currency_code ? ` · ${account.currency_code}` : ''}
              </p>
              <p className="text-sm text-text-secondary mt-1 truncate">{account.beneficiary}</p>
            </div>
          ))}
        </div>
        )}
        </div>
      )}

      {deleteTarget && (
        <DeleteModal
          title={t('banks.delete_account_title')}
          subtitle={t('banks.delete_account_subtitle').replace('{name}', deleteTarget.alias)}
          onConfirm={handleDelete}
          onCancel={() => setDeleteTarget(null)}
        />
      )}
    </div>
  )
}
