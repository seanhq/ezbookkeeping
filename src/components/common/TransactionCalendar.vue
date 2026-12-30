<template>
    <vue-date-picker v-measure-calendar inline auto-apply
                     model-type="yyyy-MM-dd"
                     :class="`transaction-calendar ${narrow ? 'narrow-calendar' : ''} ${alternateDates ? 'transaction-calendar-with-alternate-date' : ''} ${calendarClass}`"
                     :config="{ noSwipe: true, monthChangeOnArrows: false, monthChangeOnScroll: false }"
                     :time-config="{ enableTimePicker: false }"
                     :input-attrs="{ clearable: false }"
                     :readonly="readonly"
                     :dark="isDarkMode"
                     :day-names="dayNames"
                     :week-start="firstDayOfWeek"
                     :min-date="minDate"
                     :max-date="maxDate"
                     :disabled-dates="noTransactionInMonthDay"
                     :prevent-min-max-navigation="true"
                     :hide-offset-dates="true"
                     :hide-month-year-select="true"
                     v-model="dateTime">
        <template #day="{ day, date }">
            <div class="transaction-calendar-daily-amounts">
                <span :class="dayHasTransactionClass && hasVisibleAmount(day) ? dayHasTransactionClass : undefined">{{ getDisplayDay(date) }}</span>
                <span class="transaction-calendar-alternate-date" v-if="alternateDates && alternateDates[`${date.getFullYear()}-${date.getMonth() + 1}-${date.getDate()}`]">{{ alternateDates[`${date.getFullYear()}-${date.getMonth() + 1}-${date.getDate()}`] }}</span>
                <span class="transaction-calendar-daily-amount text-income"
                      v-if="showAmount && showIncomeAmount && dailyTotalAmounts && dailyTotalAmounts[day] && dailyTotalAmounts[day].income && (!dailyTotalAmounts[day].income.isZero() || dailyTotalAmounts[day].incompleteIncome)">
                    <span v-fit-amount>{{ getDailyAmount(dailyTotalAmounts[day].income, '+', dailyTotalAmounts[day].incompleteIncome) }}</span>
                </span>
                <span class="transaction-calendar-daily-amount text-expense"
                      v-if="showAmount && showExpenseAmount && dailyTotalAmounts && dailyTotalAmounts[day] && dailyTotalAmounts[day].expense && (!dailyTotalAmounts[day].expense.isZero() || dailyTotalAmounts[day].incompleteExpense)">
                    <span v-fit-amount>{{ getDailyAmount(dailyTotalAmounts[day].expense, '−', dailyTotalAmounts[day].incompleteExpense) }}</span>
                </span>
                <span class="transaction-calendar-daily-amount" v-if="!showAmount">
                    <span class="transaction-calendar-daily-amount-dot text-income" v-if="showIncomeAmount && dailyTotalAmounts && dailyTotalAmounts[day] && dailyTotalAmounts[day].income && (!dailyTotalAmounts[day].income.isZero() || dailyTotalAmounts[day].incompleteIncome)"></span>
                    <span class="transaction-calendar-daily-amount-dot text-expense" v-if="showExpenseAmount && dailyTotalAmounts && dailyTotalAmounts[day] && dailyTotalAmounts[day].expense && (!dailyTotalAmounts[day].expense.isZero() || dailyTotalAmounts[day].incompleteExpense)"></span>
                </span>
            </div>
        </template>
    </vue-date-picker>
</template>

<script setup lang="ts">
import { computed, ref, type ObjectDirective } from 'vue';
import { useI18n } from '@/locales/helpers.ts';

import { useUserStore } from '@/stores/user.ts';
import type { TransactionTotalAmount } from '@/stores/transaction.ts';

import type { BigDecimal } from '@/core/numeral.ts';
import type { CalendarAlternateDate, TextualYearMonthDay, WeekDayValue } from '@/core/datetime.ts';
import { INCOMPLETE_AMOUNT_SUFFIX } from '@/consts/numeral.ts';

import { isNumber, arrangeArrayWithNewStartIndex } from '@/lib/common.ts';
import { getYearMonthDayDateTime } from '@/lib/datetime.ts';

const props = defineProps<{
    modelValue: TextualYearMonthDay | '';
    isDarkMode: boolean;
    defaultCurrency: string | false;
    minDate: Date;
    maxDate: Date;
    weekDayNameType?: 'long' | 'short';
    dailyTotalAmounts?: Record<string, TransactionTotalAmount>;
    showAmount?: boolean;
    compactAmounts?: boolean;
    showIncomeAmount?: boolean;
    showExpenseAmount?: boolean;
    showAlternateDate?: boolean;
    readonly?: boolean;
    calendarClass?: string;
    dayHasTransactionClass?: string;
    datesHaveAnyTransactionClickable?: boolean;
}>();

const emit = defineEmits<{
    (e: 'update:modelValue', value: string): void;
}>();

const {
    getCurrentLanguageTag,
    formatBigDecimalToLocalizedNumeralsWithoutDigitGrouping,
    getAllLongWeekdayNames,
    getAllShortWeekdayNames,
    getCalendarDisplayDayOfMonthFromDateTime,
    getCalendarAlternateDates,
    formatAmountToLocalizedNumeralsWithCurrency
} = useI18n();

const userStore = useUserStore();

// A dashboard widget can be narrow even on a wide desktop.
const narrow = ref(false);
let calendarObserver: ResizeObserver | undefined;
const vMeasureCalendar: ObjectDirective<HTMLElement> = {
    mounted(el) {
        calendarObserver = new ResizeObserver(([entry]) => {
            if (entry) {
                narrow.value = entry.contentRect.width < 700;
            }
        });
        calendarObserver.observe(el);
    },
    unmounted() {
        calendarObserver?.disconnect();
    }
};

const dayNames = computed<string[]>(() => arrangeArrayWithNewStartIndex(narrow.value || props.weekDayNameType === 'short' ? getAllShortWeekdayNames() : getAllLongWeekdayNames(), firstDayOfWeek.value));
const firstDayOfWeek = computed<WeekDayValue>(() => userStore.currentUserFirstDayOfWeek);

const dateTime = computed<TextualYearMonthDay | ''>({
    get: () => props.modelValue,
    set: (value: TextualYearMonthDay | '') => emit('update:modelValue', value)
});

const alternateDates = computed<Record<TextualYearMonthDay, string> | undefined>(() => {
    if (!props.showAlternateDate) {
        return undefined;
    }

    const yearMonthDay = props.modelValue ? props.modelValue.split('-') : null;

    if (!yearMonthDay || yearMonthDay.length !== 3) {
        return undefined;
    }

    const allDates: CalendarAlternateDate[] | undefined = getCalendarAlternateDates({ year: parseInt(yearMonthDay[0] as string), month1base: parseInt(yearMonthDay[1] as string) })

    if (!allDates) {
        return undefined;
    }

    const ret: Record<TextualYearMonthDay, string> = {};

    for (const alternateDate of allDates) {
        ret[`${alternateDate.year}-${alternateDate.month}-${alternateDate.day}`] = alternateDate.displayDate;
    }

    return ret;
});

function noTransactionInMonthDay(date: Date): boolean {
    return !hasVisibleAmount(date.getDate());
}

function hasVisibleAmount(day: number): boolean {
    const dailyTotalAmount = props.dailyTotalAmounts?.[day];

    if (!dailyTotalAmount) {
        return false;
    }

    if (props.datesHaveAnyTransactionClickable) {
        return isNumber(dailyTotalAmount.transactionCount) && dailyTotalAmount.transactionCount > 0;
    } else {
        return !!(props.showIncomeAmount && dailyTotalAmount.income && (!dailyTotalAmount.income.isZero() || dailyTotalAmount.incompleteIncome))
            || !!(props.showExpenseAmount && dailyTotalAmount.expense && (!dailyTotalAmount.expense.isZero() || dailyTotalAmount.incompleteExpense));
    }
}

// Measure both the natural label and the cell, including after font and viewport changes.
// Scaling only the inner text keeps the seven columns and the date hit targets stable.
const vFitAmount: ObjectDirective<HTMLElement> = {
    mounted(el) {
        if (!el.parentElement) {
            return;
        }

        const cell = el.parentElement;
        const observer = new ResizeObserver(() => {
            const scale = Math.min(1, (cell.clientWidth - 2) / el.offsetWidth);
            el.style.transform = scale > 0 && scale < 1 ? `scaleX(${scale})` : '';
        });
        observer.observe(cell);
        observer.observe(el);
        amountObservers.set(el, observer);
    },
    unmounted(el) {
        amountObservers.get(el)?.disconnect();
        amountObservers.delete(el);
    }
};

const amountObservers = new WeakMap<HTMLElement, ResizeObserver>();

const compactNumber = computed(() => new Intl.NumberFormat(getCurrentLanguageTag().replaceAll('_', '-'), {
    notation: 'compact',
    maximumSignificantDigits: 3
}));

function getDailyAmount(amount: BigDecimal, direction: string, incomplete: boolean): string {
    const suffix = incomplete ? INCOMPLETE_AMOUNT_SUFFIX : '';

    if (!props.compactAmounts && !narrow.value) {
        return formatAmountToLocalizedNumeralsWithCurrency(amount, props.defaultCurrency) + suffix;
    }

    // Totals are stored in hundredths. Drop grouping and redundant decimals before abbreviating.
    const value = amount.truncate().divide(100);
    const digits = formatBigDecimalToLocalizedNumeralsWithoutDigitGrouping(value);
    const label = digits.length > 7 ? compactNumber.value.format(value.toDoubleNumber()) : digits;
    return (value.isNegative() ? '' : direction) + label + suffix;
}

function getDisplayDay(date: Date): string {
    return getCalendarDisplayDayOfMonthFromDateTime(getYearMonthDayDateTime(date.getFullYear(), date.getMonth() + 1, date.getDate()));
}
</script>

<style>
.transaction-calendar-daily-amounts {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
}

.transaction-calendar-alternate-date {
    margin-top: -3px;
    opacity: 0.6;
}

.transaction-calendar-daily-amount-dot {
    display: inline-block;
    width: 5px;
    height: 5px;
    border-radius: 50%;
    background-color: currentColor;
    vertical-align: middle;
}

.transaction-calendar-daily-amount-dot + .transaction-calendar-daily-amount-dot {
    margin-inline-start: 2px;
}

.dp--cell-disabled .transaction-calendar-alternate-date {
    opacity: 0.8;
}

.dp--main.transaction-calendar .dp--calendar .dp--calendar-row > .dp--calendar-item .transaction-calendar-daily-amounts > span.transaction-calendar-alternate-date,
.dp--main.transaction-calendar .dp--calendar .dp--calendar-row > .dp--calendar-item .transaction-calendar-daily-amounts > span.transaction-calendar-daily-amount {
    display: block;
    width: 100%;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
}
</style>
