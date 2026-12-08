import React from 'react'
import {createRoot} from 'react-dom/client'
import '@fontsource-variable/hanken-grotesk/wght.css'
import '@fontsource-variable/newsreader/opsz.css'
import '@fontsource-variable/newsreader/opsz-italic.css'
import '@fontsource-variable/jetbrains-mono/wght.css'
import '@fontsource/satisfy/400.css'
import './style.css'
import App from './App'
import {setLanguage} from './i18n'
import {installExternalLinkGuard} from './lib/externalLinks'
import {cachedLanguage} from './lib/preferences'

installExternalLinkGuard(document)
setLanguage(cachedLanguage())

const container = document.getElementById('root')

const root = createRoot(container!)

root.render(
    <React.StrictMode>
        <App/>
    </React.StrictMode>
)
