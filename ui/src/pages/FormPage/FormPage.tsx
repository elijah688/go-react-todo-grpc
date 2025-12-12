import React, { useState } from "react";
import {
    VStack,
    Field,
    Input,
    Textarea,
    Button,
} from "@chakra-ui/react";
import { uposertTodo } from '../../api/api'

import {
    useSelector, useDispatch,
} from 'react-redux'
import { resetEdditing, type AppState, type ToDoItem } from '../../features/app/appSlice'
import { useNavigate } from "react-router-dom";

export default function FormPage() {
    const edditingItem: ToDoItem | null = useSelector(({ app: { edditing } }: { app: AppState }) => edditing)
    const navigate = useNavigate();
    const dispatch = useDispatch()
    const [formItem, setFormItemContent] = useState(edditingItem || { id: "", title: "", content: "", createdAt: "", updatedAt: "" })

    const handleSubmit = (e: React.FormEvent) => {
        e.preventDefault();
        let now = Date.now().toString()
        if (edditingItem) {
            if (!edditingItem.createdAt) {
                edditingItem.createdAt = now
            }
            if (!edditingItem.updatedAt) {
                edditingItem.updatedAt = now
            }
        }

        uposertTodo(formItem)
        dispatch(resetEdditing())

        navigate("/")
    };

    return (
        <form onSubmit={handleSubmit} >
            <VStack maxW="md" mx="auto" mt={8} align="stretch">
                <Field.Root required>
                    <Field.Label>Title</Field.Label>
                    <Input
                        value={formItem?.title}
                        onChange={(e) => setFormItemContent((prev) => ({ ...prev, title: e.target.value }))
                        }
                        placeholder="Enter title"
                    />
                </Field.Root>
                <Field.Root required>
                    <Field.Label>Content</Field.Label>
                    <Textarea
                        value={formItem?.content}
                        onChange={(e) => setFormItemContent((prev) => ({ ...prev, content: e.target.value }))}
                        placeholder="Enter content"
                    />
                </Field.Root>

                <Button type="submit" colorScheme="blue">
                    Submit
                </Button>
            </VStack>
        </form>
    );
}
