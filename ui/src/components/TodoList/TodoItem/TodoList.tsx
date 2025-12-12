import { useEffect, useState } from 'react'
import TodoItem from "./TodoItem"
import { useDispatch, useSelector } from 'react-redux'
import { type AppState, setItems } from '../../../features/app/appSlice'
import { listTodos, deleteTodo } from '../../../api/api'

export default function TodoList() {
    const dispatch = useDispatch()
    const items = useSelector(({ app: { toDoItems } }: { app: AppState }) => toDoItems)

    const [page, setPage] = useState(0)

    const limit =  parseInt(import.meta.env.VITE_API_PAGE_SIZE)
    const [loading, setLoading] = useState(false)

    const fetchTodos = async (page: number) => {
        setLoading(true)
        try {
            const res = await listTodos({ limit, offset: page * limit })
            dispatch(setItems(res.todos))
        } finally {
            setLoading(false)
        }
    }

    useEffect(() => {
        fetchTodos(page)
    }, [page])


    const handleDelete = async (id?: string) => {
        if (!id) return
        await deleteTodo({ id })
        fetchTodos(page)
    }

    return (
        <div className="space-y-4">
            {loading && <p>Loading...</p>}
            {items.map((props, i) => (
                <TodoItem key={i} {...props} handleDelete={() => handleDelete(props.id)} />
            ))}

            <div className="flex gap-2 justify-center mt-4">
                <button
                    onClick={() => setPage(p => Math.max(p - 1, 0))}
                    disabled={page === 0}
                    className="px-4 py-2 bg-gray-200 rounded"
                >
                    Prev
                </button>

                <span className="px-4 py-2">Page {page + 1}</span>

                <button
                    onClick={() => setPage(p => p + 1)}
                    disabled={items.length < limit}
                    className="px-4 py-2 bg-gray-200 rounded"
                >
                    Next
                </button>
            </div>
        </div>
    )
}
