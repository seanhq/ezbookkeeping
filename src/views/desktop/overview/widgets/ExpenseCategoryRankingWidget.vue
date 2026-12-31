<template>
    <v-card class="overview-widget expense-ranking-widget h-100" :class="{ disabled: loading }">
        <template #title>
            <overview-widget-header :title="title || tt('Expense Category Ranking')" :icon="mdiSortVariant" />
        </template>

        <v-card-text class="overview-widget__body">
            <div class="ranking-chart" v-if="ring" aria-hidden="true" :style="{ background: ring }"></div>
            <v-list class="py-0" lines="two" v-if="rankingItems.length">
                <template :key="item.id" v-for="(item, index) in rankingItems">
                    <v-list-item class="px-0 py-1 mb-1 no-min-height" density="compact">
                        <template #prepend>
                            <router-link class="overview-widget__item-icon" :to="getTransactionItemLinkUrl(item.id)">
                                <ItemIcon size="28px" :icon-type="getCategoryIconType(item.iconType)"
                                          :icon-id="item.icon" :color="item.color" />
                            </router-link>
                        </template>
                        <router-link class="ranking-list-item link-no-color" :to="getTransactionItemLinkUrl(item.id)">
                            <div class="d-flex flex-column">
                                <div class="expense-ranking-widget__label-row">
                                    <span class="text-truncate" :title="item.name">{{ item.name }}</span>
                                    <span class="overview-widget__amount ranking-amount">{{ getDisplayAmount(item.value, rankingData.incomplete) }}</span>
                                </div>
                                <div class="expense-ranking-widget__progress">
                                    <v-progress-linear rounded :color="segmentColor(index)"
                                                       :bg-opacity="0.1" :aria-label="item.name"
                                                       :model-value="item.percent" :height="5" />
                                    <small class="ranking-percent">{{ formatPercentToLocalizedNumerals(item.percent, 2, '<0.01') }}</small>
                                </div>
                            </div>
                        </router-link>
                    </v-list-item>
                </template>
            </v-list>
            <div v-if="loading && !rankingItems.length">
                <v-skeleton-loader class="skeleton-no-margin py-4 mb-1" type="text" :key="idx" :loading="true" v-for="idx in props.itemCount"></v-skeleton-loader>
            </div>
            <div class="overview-widget__empty" v-if="!loading && !rankingItems.length">
                <v-icon :icon="mdiRhombusSplitOutline" size="32" />
                <span>{{ tt('No data') }}</span>
            </div>
        </v-card-text>
    </v-card>
</template>

<script setup lang="ts">
import { computed } from 'vue';
import OverviewWidgetHeader from './OverviewWidgetHeader.vue';

import { useI18n } from '@/locales/helpers.ts';
import {
    type CommonExpenseCategoryRankingWidgetProps,
    useExpenseCategoryRankingWidgetBase
} from '@/views/base/overview/ExpenseCategoryRankingWidgetBase.ts';

import { getCategoryIconType } from '@/lib/icon.ts';
import { getCategoryDisplayColor } from '@/lib/color.ts';
import { DEFAULT_CATEGORY_COLOR } from '@/consts/color.ts';

import {
    mdiSortVariant,
    mdiRhombusSplitOutline
} from '@mdi/js';

const props = defineProps<CommonExpenseCategoryRankingWidgetProps>();

const { tt, formatPercentToLocalizedNumerals } = useI18n();
const {
    rankingData,
    rankingItems,
    getDisplayAmount,
    getTransactionItemLinkUrl
} = useExpenseCategoryRankingWidgetBase(props);

function segmentColor(index: number): string {
    const color = rankingItems.value[index]?.color;
    const palette = ['rgb(var(--v-theme-primary))', '#9689f5', '#f7ae72', '#549ee8'];
    return color && color !== DEFAULT_CATEGORY_COLOR ? getCategoryDisplayColor(color) : palette[index % palette.length]!;
}

const ring = computed(() => {
    if (!rankingData.value.total.isPositive() || rankingData.value.items.some(item => item.percent < 0)) {
        return '';
    }

    let offset = 0;
    const stops = rankingItems.value.map((item, index) => {
        const start = offset;
        offset += item.percent;
        return `${segmentColor(index)} ${start}% ${offset}%`;
    });
    stops.push(`rgba(var(--v-theme-on-surface), 0.12) ${offset}% 100%`);
    return `conic-gradient(${stops.join(', ')})`;
});
</script>

<style scoped>
.ranking-chart {
    display: none;
}

@container overview-widget (min-width: 410px) {
    .ranking-chart {
        display: block;
        float: inline-start;
        width: min(24cqi, 116px);
        aspect-ratio: 1;
        margin-block-start: 8px;
        margin-inline-end: 20px;
        border-radius: 50%;
        mask: radial-gradient(closest-side, transparent 70%, black 72%);
    }
}

.ranking-list-item {
    display: block;
    width: 100%;
    overflow: hidden;
    text-decoration: none;
}

.ranking-percent {
    flex: 0 0 auto;
    font-size: 0.75rem;
    opacity: 0.7;
    margin-inline-start: 6px;
}

.ranking-amount {
    flex: 0 0 auto;
    opacity: 0.8;
}
</style>
