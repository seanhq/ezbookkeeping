import { describe, expect, it } from 'vitest';

import { CategoryType } from '@/core/category.ts';

import { TransactionCategory } from '@/models/transaction_category.ts';

import { getVisibleCategoryIdByNames } from '@/lib/category.ts';

function createCategory(id: string, name: string, hidden: boolean = false, subCategories: TransactionCategory[] = []): TransactionCategory {
    return TransactionCategory.of({
        id: id,
        name: name,
        parentId: '0',
        type: CategoryType.Income,
        icon: '1',
        iconType: 0,
        color: '000000',
        comment: '',
        displayOrder: 0,
        hidden: hidden,
        subCategories: subCategories.map(subCategory => ({
            id: subCategory.id,
            name: subCategory.name,
            parentId: subCategory.parentId,
            type: subCategory.type,
            icon: subCategory.icon,
            iconType: subCategory.iconType,
            color: subCategory.color,
            comment: subCategory.comment,
            displayOrder: subCategory.displayOrder,
            hidden: subCategory.hidden
        }))
    });
}

function createSubCategory(id: string, name: string, hidden: boolean = false): TransactionCategory {
    return TransactionCategory.of({
        id: id,
        name: name,
        parentId: '1',
        type: CategoryType.Income,
        icon: '1',
        iconType: 0,
        color: '000000',
        comment: '',
        displayOrder: 0,
        hidden: hidden
    });
}

describe('getVisibleCategoryIdByNames', () => {
    it('should return the matching visible sub-category by name', () => {
        const categories = [
            createCategory('1', 'Other', false, [
                createSubCategory('11', 'Other Income')
            ])
        ];

        expect(getVisibleCategoryIdByNames(categories, ['Other Income'])).toBe('11');
    });

    it('should match names case-insensitively', () => {
        const categories = [
            createCategory('1', 'Other', false, [
                createSubCategory('11', 'OTHER income')
            ])
        ];

        expect(getVisibleCategoryIdByNames(categories, ['Other Income'])).toBe('11');
    });

    it('should skip hidden categories', () => {
        const categories = [
            createCategory('1', 'Hidden', true, [
                createSubCategory('11', 'Other Income')
            ]),
            createCategory('2', 'Other', false, [
                createSubCategory('21', 'Other Income', true),
                createSubCategory('22', 'Other Income')
            ])
        ];

        expect(getVisibleCategoryIdByNames(categories, ['Other Income'])).toBe('22');
    });

    it('should return an empty string when no category matches', () => {
        const categories = [
            createCategory('1', 'Salary', false, [
                createSubCategory('11', 'Bonus')
            ])
        ];

        expect(getVisibleCategoryIdByNames(categories, ['Other Income'])).toBe('');
    });
});
