import { IfLoggedIn, useAuth, useSession } from "~/state/auth.context" 
import Button from "~/components/button"
import type { Session } from "~/services/api.client"
import Scaffold from "~/components/scaffold"
import NavBar from "~/components/navbar"
import { useEffect, useState } from "react"


function Toolbar() {
    return (
        <>
            Toolbar
        </>
    )
}

export default function Login() {
    const auth = useAuth()
    const session = useSession()

    return  (
         <Scaffold toolbar={<Toolbar />}>
            {session && session.session && <p>Hello {session.session.username} ({session.session.email})</p>}
            <Button text="Login" onClick={() => auth.login(`${window.location.origin}/login`, [])} />
         </Scaffold>
    )
}