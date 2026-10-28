# go-plugin-build-sdk — Current

## Now — REST access defaults protected (2026-10-28)

`RegisterRESTAPI` stamps schema `_apito.access=protected` when the route does not set one. `WithAccess` can mark a route public. Plugins still compile against published `v0.1.23`; EPS does not call `WithAccess`. No tag. Ask before `./command.sh save`.

Latest SDK tests cover default protected routes, explicit public routes, and
preservation of a declared access mode through registration.

## Now (2026-10-18)

README says to write Apito engine plugins in Go. A full Apache-2.0 LICENSE is present. No tag. Leave `.memory` out of the public diff. Ask before `./command.sh save`.

## Working on
- _TODO (from in-progress plans)_

## Next
- _TODO (from pending plans)_

## Last Updated
2026-07-06
