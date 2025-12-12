import { createSlice, type PayloadAction } from '@reduxjs/toolkit'

export type ToDoItem = { id: string | undefined, title: string, content: string, createdAt: string, updatedAt: string }

export type AppState = {
  toDoItems: ToDoItem[]
  edditing: ToDoItem | null
}

const initialState: AppState = {
  edditing: null, toDoItems: []
}

export const formSlice = createSlice({
  name: 'app',
  initialState,
  reducers: {
    setItems: (state, { payload: newItems }: { payload: ToDoItem[] }) => {
      return { ...state, toDoItems: newItems }
    },
    resetEdditing: (state) => {
      return { ...state, edditing: null }
    },
    setEdditing: (state, { payload: edditing }: PayloadAction<ToDoItem>) => {
      return { ...state, edditing }
    },
  },
})

// Action creators are generated for each case reducer function
export const { resetEdditing, setEdditing, setItems } = formSlice.actions

export default formSlice.reducer
