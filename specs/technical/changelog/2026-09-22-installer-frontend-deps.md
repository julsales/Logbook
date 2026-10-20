# Installer frontend dependency guard — 2026-09-22

The Wails CLI decides whether to install frontend dependencies by comparing
`frontend/package.json.md5` against `package.json` and checking that the
`node_modules` directory merely exists. A partial or interrupted `npm ci` (the
command removes `node_modules` before reinstalling) therefore left an empty
directory that Wails reported as "Installing frontend dependencies: Done" while
installing nothing, and the build failed with `Cannot find module
frontend/node_modules/typescript/bin/tsc`.

Both installers now check for `frontend/node_modules/.package-lock.json`, which
npm writes only after a completed install, and run `npm ci` themselves when it
is missing.
