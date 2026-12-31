<template>
    <v-card class="monthly-expense-widget h-100" :class="{ disabled: loading }">
        <meadow-scene />
        <template #title>
            <div class="d-flex align-center">
                <div class="d-flex align-baseline">
                    <span class="text-title-medium font-weight-bold">{{ displayDateRange?.thisMonth?.displayTime }}</span>
                    <span class="mx-1 text-title-large monthly-expense-widget__label">·</span>
                    <span class="monthly-expense-widget__label font-weight-bold text-title-small">{{ tt('Net Income') }}</span>
                </div>
                <v-btn class="ms-2" density="compact" color="inherit" variant="text"
                       :aria-label="tt('Refresh')" :icon="true" :loading="loading" @click="emit('refresh')">
                    <template #loader>
                        <v-progress-circular indeterminate size="20" />
                    </template>
                    <v-icon :icon="mdiRefresh" size="24" />
                    <v-tooltip activator="parent">{{ tt('Refresh') }}</v-tooltip>
                </v-btn>
                <v-btn class="ms-auto" density="compact" color="inherit" variant="tonal" :to="currentDetailsUrl"
                       :aria-label="tt('View Details')" :icon="mdiArrowRight" />
            </div>
        </template>

        <v-card-text class="pt-2">
            <div class="monthly-expense-widget__content">
                <div class="mt-2 d-flex align-center">
                    <span class="text-headline-small monthly-expense-widget__amount font-weight-bold">
                        <span v-if="!loading || (transactionOverview && transactionOverview.thisMonth && transactionOverview.thisMonth.valid)">{{ currentDisplayNetIncomeAmount || '-' }}</span>
                        <v-skeleton-loader class="d-inline-block skeleton-no-margin mt-3 pb-1" width="120px" type="text" :loading="true" v-else-if="loading && (!transactionOverview || !transactionOverview.thisMonth || !transactionOverview.thisMonth.valid)"></v-skeleton-loader>
                    </span>
                    <v-btn class="ms-1" density="compact" color="inherit" variant="text"
                           :aria-label="showAmountInHomePage ? tt('Hide Amount') : tt('Show Amount')"
                           :icon="true" @click="showAmountInHomePage = !showAmountInHomePage">
                        <v-icon :icon="showAmountInHomePage ? mdiEyeOffOutline : mdiEyeOutline" size="20" />
                    </v-btn>
                </div>

                <div class="monthly-expense-widget__split mt-3">
                    <div><small>↙ {{ tt('Income') }}</small><strong>{{ currentDisplayIncomeAmount || '-' }}</strong></div>
                    <div><small>↗ {{ tt('Expense') }}</small><strong>{{ currentDisplayExpenseAmount || '-' }}</strong></div>
                </div>
            </div>
        </v-card-text>
    </v-card>
</template>

<script setup lang="ts">
import MeadowScene from '@/components/common/MeadowScene.vue';
import { useI18n } from '@/locales/helpers.ts';
import { usePeriodStatisticsWidgetBase } from '@/views/base/overview/PeriodStatisticsWidgetBase.ts';

import { DateRange } from '@/core/datetime.ts';

import {
    mdiArrowRight,
    mdiRefresh,
    mdiEyeOutline,
    mdiEyeOffOutline
} from '@mdi/js';

defineProps<{
    loading: boolean;
}>();

const emit = defineEmits<{
    (e: 'refresh'): void
}>();

const { tt } = useI18n();

const {
    showAmountInHomePage,
    displayDateRange,
    transactionOverview,
    currentDetailsUrl,
    currentDisplayNetIncomeAmount,
    currentDisplayIncomeAmount,
    currentDisplayExpenseAmount
} = usePeriodStatisticsWidgetBase({
    dateType: DateRange.ThisMonth.type
});
</script>
