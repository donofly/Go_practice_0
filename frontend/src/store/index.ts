import { configureStore } from '@reduxjs/toolkit'
import { strategyApi } from '../features/strategy/strategyApi'

export const store = configureStore({
  reducer: {
    [strategyApi.reducerPath]: strategyApi.reducer,
  },
  middleware: (getDefaultMiddleware) =>
    getDefaultMiddleware().concat(strategyApi.middleware),
})

export type RootState = ReturnType<typeof store.getState>
export type AppDispatch = typeof store.dispatch