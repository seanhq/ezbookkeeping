<template>
    <v-card class="monthly-expense-widget h-100" :class="{ disabled: loading }">
        <template #title>
            <div class="d-flex align-end">
                <div class="d-flex align-baseline">
                    <span class="text-headline-small font-weight-bold">{{ displayDateRange?.thisMonth?.displayTime }}</span>
                    <span class="mx-1 text-title-large monthly-expense-widget__label">·</span>
                    <span class="monthly-expense-widget__label font-weight-bold text-title-small">{{ tt('Expense') }}</span>
                </div>
                <v-btn class="ms-2" density="compact" color="white" variant="text"
                       :aria-label="tt('Refresh')" :icon="true" :loading="loading" @click="emit('refresh')">
                    <template #loader>
                        <v-progress-circular indeterminate size="20" />
                    </template>
                    <v-icon :icon="mdiRefresh" size="24" />
                    <v-tooltip activator="parent">{{ tt('Refresh') }}</v-tooltip>
                </v-btn>
            </div>
        </template>

        <v-card-text class="pt-2">
            <div class="monthly-expense-widget__content">
                <div class="mt-2 d-flex align-center">
                    <span class="text-headline-small monthly-expense-widget__amount font-weight-bold">
                        <span v-if="!loading || (transactionOverview && transactionOverview.thisMonth && transactionOverview.thisMonth.valid)">{{ transactionOverview && transactionOverview.thisMonth ? getDisplayExpenseAmount(transactionOverview.thisMonth) : '-' }}</span>
                        <v-skeleton-loader class="d-inline-block skeleton-no-margin mt-3 pb-1" width="120px" type="text" :loading="true" v-else-if="loading && (!transactionOverview || !transactionOverview.thisMonth || !transactionOverview.thisMonth.valid)"></v-skeleton-loader>
                    </span>
                    <v-btn class="ms-1" density="compact" color="white" variant="text"
                           :aria-label="showAmountInHomePage ? tt('Hide Amount') : tt('Show Amount')"
                           :icon="true" @click="showAmountInHomePage = !showAmountInHomePage">
                        <v-icon :icon="showAmountInHomePage ? mdiEyeOffOutline : mdiEyeOutline" size="20" />
                    </v-btn>
                </div>

                <div class="monthly-expense-widget__income mt-2">
                    <span class="monthly-expense-widget__income-dot"></span>
                    <span class="monthly-expense-widget__label text-truncate">{{ tt('Monthly income') }}</span>
                    <span class="font-weight-bold text-body-medium text-truncate" v-if="!loading || (transactionOverview && transactionOverview.thisMonth && transactionOverview.thisMonth.valid)">{{ transactionOverview && transactionOverview.thisMonth ? getDisplayIncomeAmount(transactionOverview.thisMonth) : '-' }}</span>
                    <v-skeleton-loader class="d-inline-block skeleton-no-margin mt-1 pb-1" width="100px" type="text" :loading="true" v-else-if="loading && (!transactionOverview || !transactionOverview.thisMonth || !transactionOverview.thisMonth.valid)"></v-skeleton-loader>
                </div>

                <v-btn class="monthly-expense-widget__details mt-4" color="white" variant="tonal" :to="currentDetailsUrl">{{ tt('View Details') }}</v-btn>
            </div>
        </v-card-text>
    </v-card>
</template>

<script setup lang="ts">
import { useI18n } from '@/locales/helpers.ts';
import { usePeriodStatisticsWidgetBase } from '@/views/base/overview/PeriodStatisticsWidgetBase.ts';

import { DateRange } from '@/core/datetime.ts';

import {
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
    getDisplayIncomeAmount,
    getDisplayExpenseAmount
} = usePeriodStatisticsWidgetBase({
    dateType: DateRange.ThisMonth.type
});
</script>
