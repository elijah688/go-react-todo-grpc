import { configureStore } from '@reduxjs/toolkit'
import counterReducer from '../../features/count/counterSlice'

export default configureStore({
  reducer: {
    counter: counterReducer,
  },
})
