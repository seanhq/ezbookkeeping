<template>
    <f7-card class="expense-spark" :class="{ 'skeleton-text': loading }">
        <header>
            <strong>{{ title || tt('Expense Trends') }}</strong>
            <small>{{ displayDateRange?.thisMonth?.displayTime }} · {{ days[0]?.date }}–{{ days.at(-1)?.date }}</small>
        </header>
        <div class="expense-spark__total">{{ loading ? '0.00' : total }}</div>
        <template v-if="showAmountInHomePage && !loading">
            <svg viewBox="0 0 300 68" preserveAspectRatio="none" aria-hidden="true">
                <defs>
                    <linearGradient :id="gradientId" x2="0" y2="1">
                        <stop stop-color="currentColor" stop-opacity="0.38" />
                        <stop offset="1" stop-color="currentColor" stop-opacity="0" />
                    </linearGradient>
                </defs>
                <path d="M0 14H300M0 38H300M0 62H300" stroke="currentColor" stroke-opacity=".2" stroke-dasharray="3 4" />
                <path v-if="points.length > 1" :d="curve + ' V68 H0 Z'" :fill="'url(#' + gradientId + ')'" />
                <path :d="curve" stroke="currentColor" stroke-width="2.5" fill="none" vector-effect="non-scaling-stroke" />
                <circle v-for="point in points" :key="point.day" :cx="point.x" :cy="point.y" r="2.6" fill="currentColor" />
            </svg>
            <div class="expense-spark__dates" dir="ltr">
                <small v-for="day in days" :key="day.date" :title="getDisplayAmount(day.amount, day.incomplete)">
                    {{ day.date }}
                    <span class="expense-spark__accessible">{{ getDisplayAmount(day.amount, day.incomplete) }}</span>
                </small>
            </div>
        </template>
    </f7-card>
</template>

<script setup lang="ts">
import { computed, useId } from 'vue';
import { useI18n } from '@/locales/helpers.ts';
import { useOverviewStore } from '@/stores/overview.ts';
import { usePeriodStatisticsWidgetBase } from '@/views/base/overview/PeriodStatisticsWidgetBase.ts';
import { parseDateTimeFromUnixTime } from '@/lib/datetime.ts';
import { BIG_DECIMAL_ZERO } from '@/lib/numeral.ts';

defineProps<{ loading: boolean; title?: string }>();

const { tt } = useI18n();
const overview = useOverviewStore();
const { getDisplayAmount, displayDateRange, showAmountInHomePage } = usePeriodStatisticsWidgetBase({});
const gradientId = useId();

// The calendar store covers one month. Never substitute zeroes for days outside it.
const days = computed(() => {
    const month = overview.transactionDataRange.thisMonth;
    const end = Math.min(month.endTime, overview.transactionDataRange.today.endTime);
    const last = parseDateTimeFromUnixTime(end).getGregorianCalendarDay();
    const first = Math.max(1, last - 6);
    return Array.from({ length: last - first + 1 }, (_, index) => {
        const date = first + index;
        const item = overview.currentMonthTransactionIncomeExpenseDailyTotalAmounts[date];
        return { date, amount: item?.expense ?? BIG_DECIMAL_ZERO, incomplete: !!item?.incompleteExpense };
    });
});

const total = computed(() => getDisplayAmount(
    days.value.reduce((sum, item) => sum.add(item.amount), BIG_DECIMAL_ZERO),
    days.value.some(item => item.incomplete)
));

const points = computed(() => {
    const values = days.value.map(item => item.amount.toDoubleNumber());
    const low = Math.min(0, ...values);
    const range = Math.max(0, ...values) - low || 1;
    return values.map((value, index) => ({
        day: index,
        x: values.length === 1 ? 150 : index * 300 / (values.length - 1),
        y: 62 - (value - low) * 56 / range
    }));
});

const curve = computed(() => points.value.map(({ x, y }, index, all) => {
    const prev = all[index - 1];
    if (!prev) {
        return `M${x} ${y}`;
    }
    const mid = (prev.x + x) / 2;
    return `C${mid} ${prev.y} ${mid} ${y} ${x} ${y}`;
}).join(' '));
</script>

<style scoped>
.expense-spark {
    padding: 16px 20px;
    color: var(--overview-text, inherit);
}

header, .expense-spark__dates {
    display: flex;
    align-items: center;
    justify-content: space-between;
}

small {
    color: var(--overview-muted, inherit);
}

.expense-spark__dates small:only-child {
    margin: auto;
}

.expense-spark__total {
    font-size: 1.22em;
    font-weight: 650;
    margin-block: 6px;
    overflow-wrap: anywhere;
}

svg {
    display: block;
    overflow: visible;
    width: 100%;
    height: 68px;
    color: var(--overview-accent, var(--f7-theme-color));
}

.expense-spark__accessible {
    position: absolute;
    clip-path: inset(100%);
    width: 1px;
    height: 1px;
    overflow: hidden;
}
</style>
