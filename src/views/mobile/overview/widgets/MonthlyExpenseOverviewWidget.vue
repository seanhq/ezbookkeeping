<template>
    <f7-card class="home-summary-card no-margin-top margin-bottom" :class="{ 'skeleton-text': loading, 'meadow-card': useDefaultBackground }" :style="cardStyle">
        <meadow-scene v-if="useDefaultBackground" />
        <f7-card-header class="display-block" :style="cardHeaderStyle">
            <div class="home-summary-title">
                <span>{{ displayDateRange?.thisMonth?.displayTime }} · {{ tt('Net Income') }}</span>
                <f7-link :style="iconStyle" :aria-label="showAmountInHomePage ? tt('Hide Amount') : tt('Show Amount')"
                         @click="showAmountInHomePage = !showAmountInHomePage">
                    <f7-icon class="ebk-hide-icon" :f7="showAmountInHomePage ? 'eye_slash_fill' : 'eye_fill'"></f7-icon>
                </f7-link>
            </div>
            <div class="month-balance">{{ loading ? '0.00' : currentDisplayNetIncomeAmount || '-' }}</div>
            <div class="home-summary-split">
                <div><small>↙ {{ tt('Income') }}</small><strong>{{ loading ? '0.00' : currentDisplayIncomeAmount || '-' }}</strong></div>
                <div><small>↗ {{ tt('Expense') }}</small><strong>{{ loading ? '0.00' : currentDisplayExpenseAmount || '-' }}</strong></div>
            </div>
        </f7-card-header>
    </f7-card>
</template>

<script setup lang="ts">
import MeadowScene from '@/components/common/MeadowScene.vue';
import { computed } from 'vue';

import { useI18n } from '@/locales/helpers.ts';
import { usePeriodStatisticsWidgetBase } from '@/views/base/overview/PeriodStatisticsWidgetBase.ts';

import { useEnvironmentsStore } from '@/stores/environment.ts';

import { DateRange } from '@/core/datetime.ts';
import type { ColorValue } from '@/core/color.ts';
import {
    DEFAULT_MOBILE_OVERVIEW_WIDGET_LIGHT_BACKGROUND_COLOR,
    DEFAULT_MOBILE_OVERVIEW_WIDGET_DARK_BACKGROUND_COLOR
} from '@/consts/color.ts';

import { getDisplayColor, getContrastTextColor, getContrastIconColor } from '@/lib/color.ts';

const props = defineProps<{
    loading: boolean;
    height: number;
    lightBackgroundColor?: ColorValue;
    darkBackgroundColor?: ColorValue;
}>();

const environmentsStore = useEnvironmentsStore();

const isDarkMode = computed<boolean>(() => environmentsStore.framework7DarkMode || false);
const backgroundColor = computed<ColorValue>(() => isDarkMode.value ?
    props.darkBackgroundColor ?? DEFAULT_MOBILE_OVERVIEW_WIDGET_DARK_BACKGROUND_COLOR :
    props.lightBackgroundColor ?? DEFAULT_MOBILE_OVERVIEW_WIDGET_LIGHT_BACKGROUND_COLOR);
const useDefaultBackground = computed(() => backgroundColor.value === (isDarkMode.value ?
    DEFAULT_MOBILE_OVERVIEW_WIDGET_DARK_BACKGROUND_COLOR : DEFAULT_MOBILE_OVERVIEW_WIDGET_LIGHT_BACKGROUND_COLOR));
const foregroundColor = computed(() => useDefaultBackground.value ? 'var(--meadow-ink)' : getDisplayColor(getContrastTextColor(backgroundColor.value)));
const iconColor = computed(() => useDefaultBackground.value ? 'var(--meadow-ink)' : getDisplayColor(getContrastIconColor(backgroundColor.value)));

const cardStyle = computed<Record<string, string>>(() => ({
    'background-color': getDisplayColor(backgroundColor.value),
    'color': foregroundColor.value
}));

const cardHeaderStyle = computed<Record<string, string>>(() => {
    const finalStyle: Record<string, string> = {
        color: foregroundColor.value
    };

    if (props.height === 1) {
        finalStyle['padding-top'] = '10px';
    } else if (props.height === 2) {
        finalStyle['padding-top'] = '38px';
    } else {
        finalStyle['padding-top'] = '42px';
    }

    return finalStyle;
});

const iconStyle = computed<Record<string, string>>(() => ({
    color: iconColor.value,
    opacity: '1'
}));

const { tt } = useI18n();
const {
    showAmountInHomePage,
    displayDateRange,
    currentDisplayIncomeAmount,
    currentDisplayExpenseAmount,
    currentDisplayNetIncomeAmount
} = usePeriodStatisticsWidgetBase({ dateType: DateRange.ThisMonth.type });
</script>

<style>
.home-summary-card.meadow-card {
    --meadow-ink: #4f321e;
    isolation: isolate;
    position: relative;
    overflow: hidden;
    background-color: #ffedc5 !important;
}

.dark .home-summary-card.meadow-card {
    --meadow-ink: #fff3d9;
    background-color: #241e26 !important;
}

.home-summary-card .card-header {
    overflow-wrap: anywhere;
    padding-inline: 20px;
    padding-bottom: 18px;
}

.home-summary-title {
    display: flex;
    align-items: center;
    gap: 12px;
    font-size: 0.9em;
}

.home-summary-title .link {
    min-width: 34px;
    min-height: 34px;
}

.home-summary-card .month-balance {
    font-size: clamp(26px, 9vw, 40px);
    line-height: 1.25;
    font-weight: 700;
    letter-spacing: -0.025em;
}

.home-summary-split {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 12px;
    margin-top: 16px;
    font-size: 0.92em;
}

.home-summary-split small {
    display: block;
    opacity: 0.84;
    margin-bottom: 4px;
}
</style>
