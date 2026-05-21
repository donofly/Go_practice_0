import { createApi, fetchBaseQuery } from '@reduxjs/toolkit/query/react'

export const strategyApi = createApi({
  reducerPath: 'strategyApi',
  // 自動對齊後端的網址基底
  baseQuery: fetchBaseQuery({
    baseUrl: 'http://localhost:8080/api/v1',
    prepareHeaders: (headers) => {
      // 💡 自動防禦：每次發請求，只要 localStorage 有 Token 就自動塞進 Authorization Header
      const token = localStorage.getItem('token')
      if (token) {
        headers.set('Authorization', `Bearer ${token}`)
      }
      return headers
    },
  }),
  tagTypes: ['Strategy'], // 用於資料更新後自動重新整理（Invalidate）
  endpoints: (builder) => ({
    // 登入 API
    login: builder.mutation({
      query: (credentials) => ({
        url: '/auth/login',
        method: 'POST',
        body: credentials,
      }),
    }),
    // 獲取當前使用者資訊
    getMe: builder.query({
      query: () => '/auth/me',
    }),
    // 策略列表（支援分頁、篩選、排序）
    getStrategies: builder.query({
      query: (params) => ({
        url: '/strategies',
        method: 'GET',
        params: params, // 自動把物件轉為 ?page=1&page_size=20
      }),
      providesTags: ['Strategy'],
    }),
    // 新增策略
    createStrategy: builder.mutation({
      query: (newStrategy) => ({
        url: '/strategies',
        method: 'POST',
        body: newStrategy,
      }),
      invalidatesTags: ['Strategy'], // 💡 新增完後，通知列表自動重刷
    }),
    // 更新策略
    updateStrategy: builder.mutation({
      query: ({ id, ...body }) => ({
        url: `/strategies/${id}`,
        method: 'PUT',
        body: body,
      }),
      invalidatesTags: ['Strategy'],
    }),
    // 刪除策略
    deleteStrategy: builder.mutation({
      query: (id) => ({
        url: `/strategies/${id}`,
        method: 'DELETE',
      }),
      invalidatesTags: ['Strategy'],
    }),
  }),
})

export const {
  useLoginMutation,
  useGetMeQuery,
  useGetStrategiesQuery,
  useCreateStrategyMutation,
  useUpdateStrategyMutation,
  useDeleteStrategyMutation,
} = strategyApi