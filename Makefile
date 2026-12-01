.PHONY: build build-backend build-frontend test test-backend test-frontend test-frontend-critical

FRONTEND_CRITICAL_VITEST := \
	src/i18n/__tests__/localeKeyCompleteness.spec.ts \
	src/api/__tests__/client.spec.ts \
	src/api/__tests__/tokenRefresh.spec.ts \
	src/api/__tests__/keys.bulkUpdate.spec.ts \
	src/composables/__tests__/useGeminiOAuth.errors.spec.ts \
	src/composables/__tests__/useModelWhitelist.spec.ts \
	src/utils/__tests__/geminiExplicitCache.spec.ts \
	src/utils/__tests__/branding.spec.ts \
	src/utils/__tests__/contactModal.spec.ts \
	src/stores/__tests__/app.spec.ts \
	src/components/layout/__tests__/ContactDialog.spec.ts \
	src/components/account/__tests__/AccountUsageCell.spec.ts \
	src/components/account/__tests__/OpenAIReferralCell.spec.ts \
	src/components/account/__tests__/OpenAIReferralCell.transport.spec.ts \
	src/components/account/__tests__/OpenAIQuotaResetCell.spark_shadow.spec.ts \
	src/constants/__tests__/platforms.spec.ts \
	src/components/account/__tests__/credentialsBuilder.platformCatalog.spec.ts \
	src/components/account/__tests__/CNProviderQuotaCell.spec.ts \
	src/components/account/__tests__/CreateAccountModal.spec.ts \
	src/components/account/__tests__/EditAccountModal.spec.ts \
	src/components/account/__tests__/ModelWhitelistSelector.spec.ts \
	src/components/account/__tests__/UsageProgressBar.spec.ts \
	src/components/account/__tests__/credentialsBuilder.spec.ts \
	src/components/account/__tests__/OpenCodeGoProtocolRulesEditor.spec.ts \
	src/components/admin/group/__tests__/GroupI18nField.spec.ts \
	src/components/admin/group/__tests__/GroupRPMOverridesModal.requests.spec.ts \
	src/components/admin/group/__tests__/GroupRateMultipliersModal.edit.spec.ts \
	src/components/keys/__tests__/BulkEditKeysModal.spec.ts \
	src/components/common/__tests__/LocaleSwitcher.spec.ts \
	src/components/common/__tests__/Select.ime.spec.ts \
	src/components/admin/user/__tests__/UserPlatformQuotaModal.spec.ts \
	src/views/user/__tests__/KeysView.spec.ts \
	src/api/__tests__/channelMonitorV2.spec.ts \
	src/components/modelPlaza/__tests__/ModelPlazaContent.spec.ts \
	src/views/__tests__/ModelPlazaView.spec.ts \
	src/components/modelPlaza/__tests__/PlazaPriceSheet.spec.ts \
	src/components/modelPlaza/__tests__/plazaCatalog.spec.ts \
	src/views/auth/__tests__/LinuxDoCallbackView.spec.ts \
	src/views/auth/__tests__/WechatCallbackView.spec.ts \
	src/views/auth/__tests__/MCPOAuthAuthorizeView.spec.ts \
	src/views/user/__tests__/PaymentView.spec.ts \
	src/views/user/__tests__/StripePaymentView.spec.ts \
	src/views/user/__tests__/PaymentResultView.spec.ts \
	src/components/payment/__tests__/rechargePackages.spec.ts \
	src/components/payment/__tests__/RechargeCheckoutDialog.spec.ts \
	src/components/payment/__tests__/RechargeCreditLine.spec.ts \
	src/components/payment/__tests__/RechargePackageSettingsEditor.spec.ts \
	src/components/payment/__tests__/RechargeBonusSettings.spec.ts \
	src/components/payment/__tests__/RechargePackageGrid.spec.ts \
	src/components/payment/__tests__/currency.spec.ts \
	src/components/payment/__tests__/paymentCountdown.spec.ts \
	src/views/user/__tests__/ChannelStatusView.mode.spec.ts \
	src/views/user/__tests__/ChannelStatusV1View.details.spec.ts \
	src/components/user/profile/__tests__/ProfileInfoCard.spec.ts \
	src/components/user/profile/__tests__/ProfileIdentityBindingsSection.spec.ts \
	src/views/admin/__tests__/SettingsView.spec.ts \
	src/views/admin/__tests__/backupObjectStorage.spec.ts \
	src/views/admin/__tests__/groupsVoicePricing.spec.ts \
	src/views/admin/__tests__/groupsImagePricing.spec.ts \
	src/views/admin/ops/components/__tests__/OpsDashboardHeader.timezone.spec.ts \
	src/views/admin/ops/components/__tests__/OpsRequestDetailsModal.spec.ts \
	src/features/channel-monitor-v2/__tests__/MonitorSettingsPanel.spec.ts \
	src/features/channel-monitor-v2/__tests__/designSystem.structure.spec.ts \
	src/features/channel-monitor-v2/__tests__/monitorFormat.spec.ts \
	src/features/channel-monitor-v2/__tests__/monitorZoom.spec.ts \
	src/components/admin/channel/__tests__/PricingEntryCard.modelDefaultPrice.spec.ts

# 一键编译前后端
build: build-backend build-frontend

# 编译后端（复用 backend/Makefile）
build-backend:
	@$(MAKE) -C backend build

# 编译前端（需要已安装依赖）
build-frontend:
	@pnpm --dir frontend run build

# 运行测试（后端 + 前端）
test: test-backend test-frontend

test-backend:
	@$(MAKE) -C backend test

test-frontend:
	@pnpm --dir frontend run lint:check
	@pnpm --dir frontend run typecheck
	@$(MAKE) test-frontend-critical

test-frontend-critical:
	@pnpm --dir frontend exec vitest run $(FRONTEND_CRITICAL_VITEST)
