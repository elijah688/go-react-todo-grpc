import { Card, CardHeader, CardBody, CardFooter, Heading, Text, Button } from "@chakra-ui/react";


import { useDispatch } from 'react-redux'
import { setEdditing } from "../../../features/app/appSlice";
import { useNavigate } from "react-router-dom";


type Props = {
    id?: string,
    title: string;
    content: string;
    createdAt: string;
    updatedAt: string;
    handleDelete: (id?: string | undefined) => Promise<void>
};


export default function TodoItem({ id, title, content, createdAt, updatedAt, handleDelete }: Props) {

    const navigate = useNavigate()
    const dispatch = useDispatch()

    return (
        <Card.Root className="shadow-xl rounded-2xl border border-gray-200 bg-white">
            <CardHeader>
                <Heading size="md" className="text-gray-800">
                    {title}
                </Heading>
            </CardHeader>

            <CardBody>
                <Text className="text-gray-600">
                    {content}
                </Text>
            </CardBody>

            <CardFooter className="flex gap-3 justify-end">
                <Button
                    colorScheme="blue"
                    variant="solid"
                    onClick={() => {
                        dispatch(setEdditing({ id, title, content, createdAt, updatedAt }))
                        navigate("/form")
                    }}
                    className="px-4"
                >
                    Update
                </Button>

                <Button
                    colorScheme="red"
                    variant="outline"
                    onClick={async () => await handleDelete(id)}
                    className="px-4"
                >
                    Delete
                </Button>
            </CardFooter>
        </Card.Root>
    );
}
