import { configureStore } from '@reduxjs/toolkit'
import appReducer from '../src/features/app/appSlice'

export default configureStore({
  reducer: {
    app: appReducer,
  },
})
