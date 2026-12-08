import React from 'react'
import {createRoot} from 'react-dom/client'
import '@fontsource-variable/hanken-grotesk/wght.css'
import '@fontsource-variable/newsreader/opsz.css'
import '@fontsource-variable/newsreader/opsz-italic.css'
import '@fontsource-variable/jetbrains-mono/wght.css'
import '@fontsource/satisfy/400.css'
import './style.css'
import App from './App'
import {installExternalLinkGuard} from './lib/externalLinks'

installExternalLinkGuard(document)

const container = document.getElementById('root')

const root = createRoot(container!)

root.render(
    <React.StrictMode>
        <App/>
    </React.StrictMode>
)
