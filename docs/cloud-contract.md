# Dotnote Cloud client contract

The desktop client talks to `auth-api-be` and Dotnote Core. The Core base URL is stored in the profile file `cloud-settings.json` and defaults to `https://api.dotnoteapp.com`. A saved Core URL wins over that default. Only HTTPS URLs are valid, or HTTP on loopback. A development build can point at a local Core in Settings > Profile > Dotnote Core URL, for example `http://127.0.0.1:18080`. The auth base URL is discovered from Core and stored in the same file for token refresh. The refresh token is stored only in the system keyring service `dotnote-cloud`. The access token and the device code stay in memory.

## Sign-in

Profile shows a Sign in button when there is no session. The client calls `GET {core}/config`, then `POST {auth}/auth/device/start` with `{device_name}` set to the machine name. It shows the returned `user_code`, opens `link_url?code=` with that code, and polls `POST {auth}/auth/device/token` with `{device_code}` every `interval` seconds until the response is 200, 410, or the person cancels. HTTP 202 means the browser approval is still pending. A successful poll returns the same `{token, refresh_token, data}` body as a normal session. The auth URL is not entered in the app. The Core URL is editable only in the collapsed Advanced section.

## Auth

- `GET {core}/config` is public and returns `{"data":{"auth_url","link_url"}}`.
- `POST {auth}/auth/device/start` returns 201 `{device_code, user_code, expires_in, interval}`.
- `POST {auth}/auth/device/token` returns 202 while pending, 200 with the session, 404 for an unknown code, and 410 when the code expired or was already redeemed.
- `POST {auth}/auth/refresh` with `{refresh_token}` returns a rotated `{token, refresh_token}`.
- `GET {auth}/user/me` returns `{data}` with `username`, `email`, `first_name` and `last_name`.
- The client refreshes the access token when less than one minute remains, and retries once after HTTP 401. A rejected refresh clears the local session.

## Core account

- `GET {core}/profile` and, on `404`, `POST {core}/profile` with `{email, name}`.
- `GET {core}/profile/account` returns plan, entitlements, subscription, trial, storage and AI usage inside `{data}`.

## Dotnote AI

Core now serves `POST {core}/ai/chat/completions`. The request is OpenAI-compatible chat completions and uses the account access token as `Authorization: Bearer`. The desktop always sends `dotnote-ai-chat`. Core picks the real model and reports `dotnote-ai-chat` in the response. The response body uses `choices[0].message.content`. Response headers `X-Dotnote-Usage-Remaining` (micro-USD) and `X-Dotnote-Usage-Reset` (UTC timestamp) are kept for Preferences. HTTP 402, or a body code `ai:usage`, means the monthly balance is used. `ai:usage:free` means the free Dotnote AI balance is used. HTTP 401, or `ai:account`, means the session is required. HTTP 403, or `ai:entitlement`, means the plan does not include Dotnote AI. `ai:entitlement:free-ended` means the free month has ended.

## Cloud storage

Core provides `GET`, `POST` and `DELETE /sync/library`, `POST /sync/uploads`, `POST /sync/commit`, `GET /sync/changes`, and `POST /sync/downloads`. The client requests uploads, downloads and commits in batches of at most 100. `GET /sync/library` returning `sync:library:not-found` is a successful storage check with no library yet.

Transfers use Core's signed URLs without sending the session token or following redirects. URLs must use HTTPS, or HTTP only on this computer. Downloads are size-limited and checked against `Content-Length`; a rejected expired URL is requested again once. The library key and recovery code are stored only in the system keyring under `dotnote-sync`, scoped to the profile and account.

Quota failures use `sync:quota`. Missing or expired Cloud Sync access uses `sync:access:forbidden` or `sync:access:expired`. An ended free month with no subscription uses `sync:access:free-ended`. Missing or mismatched libraries and missing or invalid objects are reported separately.
