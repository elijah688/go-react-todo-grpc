import { Link, useLocation } from "react-router-dom";
import { resetEdditing } from '../../features/app/appSlice'
import { useDispatch } from "react-redux";

type Props = {
    children: React.ReactNode
}
export default function Layout({ children }: Props) {
    const { pathname } = useLocation();

    const active = "text-blue-600 font-bold underline";
    const base = "text-blue-600";

    const dispatch = useDispatch()

    return (
        <>
            <ul className="flex w-full bg-gray-100 p-4 gap-4">
                <li>
                    <Link
                        to="/form"
                        className={pathname === "/form" ? active : base}
                        onClick={() => dispatch(resetEdditing())}
                    >
                        Form
                    </Link>
                </li>

                <li>
                    <Link
                        to="/"
                        className={pathname === "/" ? active : base}
                    >
                        List
                    </Link>
                </li>
            </ul>

            {children}
        </>
    );
}
