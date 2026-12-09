import { useQuery } from '@tanstack/react-query'
import { api } from '@/shared/api/client'

export const useCategories = () => useQuery({ queryKey: ['catalog', 'categories'], queryFn: () => api('/catalog/categories') })
export const useTaxRates = () => useQuery({ queryKey: ['org', 'tax-rates'], queryFn: () => api('/org/tax-rates') })

export const UNITS = [
  { value: 'pc', label: 'Piece (pc)' },
  { value: 'box', label: 'Box' },
  { value: 'pack', label: 'Pack' },
  { value: 'kg', label: 'Kilogram (kg)' },
  { value: 'g', label: 'Gram (g)' },
  { value: 'l', label: 'Litre (l)' },
  { value: 'ml', label: 'Millilitre (ml)' },
  { value: 'm', label: 'Metre (m)' },
]
