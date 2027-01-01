# FlyoverNotifier API

Every route this server answers, apart from the pages at /login/*, /join/*, /i/{scope} and /docs/*. Generated from the code by scripts/api_docs.sh: an app's own routes get their docs the same way, and a test fails until they do.

This file is generated: do not edit it. Change the docs next to the handlers and run `scripts/api_docs.sh`.

## Contents

- [Calling the API](#calling-the-api)
- [Errors](#errors)
- [Account](#account)
- [Sign-in](#sign-in)
- [API keys](#api-keys)
- [Files](#files)
- [Admin](#admin)
- [Invite links](#invite-links)
- [Owner](#owner)
- [Webhooks](#webhooks)
- [Monitoring](#monitoring)
- [Flyovers](#flyovers)
- [Instances](#instances)
- [Maps](#maps)
- [Notifications](#notifications)
- [Sources](#sources)
- [Schemas](#schemas)

## Calling the API

| Way in | How |
|---|---|
| Browser session | A browser session. Its POSTs carry csrf_token in the body. The cookie's name is server.cookie_name, with the __Host- prefix while server.secure_cookies is on. |
| API key | An API key, as Authorization: Bearer <id>.<secret>. |

## Errors

An error reply is a JSON object whose `error` says what went wrong.

| Status | Meaning | Body |
|---|---|---|
| 400 | The request was refused as it stands. | [`Error`](#error) |
| 401 | Not signed in. | [`Error`](#error) |
| 403 | Not allowed, or a bad csrf_token. | [`Error`](#error) |
| 404 | No such thing, or this feature is switched off. | [`Error`](#error) |
| 409 | The record has moved on: an undo too late, or a stale edit. | [`Error`](#error) |
| 410 | Gone for good: an instance that was deleted. | [`Error`](#error) |
| 413 | Over a size or storage limit. | [`Error`](#error) |
| 429 | Too many requests. | [`Error`](#error) |
| 503 | In maintenance mode, or the instance is being restored. Retry-After says when to try again. | [`Maintenance`](#maintenance) |

## Account

| Method | Path | Summary | Who may call |
|---|---|---|---|
| POST | [`/api/account/login-link`](#post-apiaccountlogin-link) | A login link for yourself | browser session or API key, anyone signed in |
| POST | [`/api/account/login-link/cancel`](#post-apiaccountlogin-linkcancel) | Stop your own login link working | browser session or API key, anyone signed in |
| POST | [`/api/account/password`](#post-apiaccountpassword) | Set or clear your password | browser session only, anyone signed in |
| POST | [`/api/account/pin`](#post-apiaccountpin) | Set or clear your PIN | browser session only, anyone signed in |
| POST | [`/api/account/rename`](#post-apiaccountrename) | Rename your account | browser session or API key, anyone signed in |
| GET | [`/api/account/sessions`](#get-apiaccountsessions) | Your signed-in devices | browser session or API key, anyone signed in |
| POST | [`/api/account/sessions/revoke-others`](#post-apiaccountsessionsrevoke-others) | Sign out every other device | browser session or API key, anyone signed in |
| POST | [`/api/account/sessions/{session_id}/label`](#post-apiaccountsessionssession_idlabel) | Name one of your devices | browser session or API key, anyone signed in |
| POST | [`/api/account/sessions/{session_id}/revoke`](#post-apiaccountsessionssession_idrevoke) | Sign out one of your devices | browser session or API key, anyone signed in |
| POST | [`/api/account/shortcuts`](#post-apiaccountshortcuts) | Change your keyboard shortcuts | browser session or API key, anyone signed in |
| POST | [`/api/account/theme`](#post-apiaccounttheme) | Pick your theme | browser session or API key, anyone signed in |
| POST | [`/api/account/themes`](#post-apiaccountthemes) | Replace your own themes | browser session or API key, anyone signed in |
| POST | [`/api/account/two-factor/confirm`](#post-apiaccounttwo-factorconfirm) | Turn two-factor on | browser session only, anyone signed in |
| POST | [`/api/account/two-factor/disable`](#post-apiaccounttwo-factordisable) | Turn two-factor off | browser session only, anyone signed in |
| POST | [`/api/account/two-factor/start`](#post-apiaccounttwo-factorstart) | Begin two-factor setup | browser session only, anyone signed in |
| GET | [`/api/account/view-links`](#get-apiaccountview-links) | Your view links | browser session only, anyone signed in |
| POST | [`/api/account/view-links`](#post-apiaccountview-links) | Make a view link to your account | browser session only, anyone signed in |
| POST | [`/api/account/view-links/{link_id}/revoke`](#post-apiaccountview-linkslink_idrevoke) | Stop one of your view links | browser session only, anyone signed in |
| POST | [`/api/bulk/account/sessions/revoke`](#post-apibulkaccountsessionsrevoke) | Sign out one of your devices, for many at once | browser session or API key, anyone signed in |
| GET | [`/api/changes`](#get-apichanges) | Hear when what a page shows has changed | browser session only, anyone signed in |
| GET | [`/api/language`](#get-apilanguage) | The UI's text | anyone |
| POST | [`/api/logout`](#post-apilogout) | Sign out | browser session or API key, anyone signed in |
| POST | [`/api/logs/events`](#post-apilogsevents) | Record what happened on the page | browser session or API key, anyone signed in |
| GET | [`/api/me`](#get-apime) | Who am I | browser session or API key, anyone signed in |
| GET | [`/api/team`](#get-apiteam) | List team | browser session or API key, anyone signed in |

### POST /api/account/login-link

A login link for yourself

A link that signs your own account in on a browser or another device. An API key may ask only if your account let it, from a browser session (POST /api/keys/{key_id}/sign-in); its link works once, for at most 15 minutes.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`create_my_login_link`](mcp.md#create_my_login_link) |
| Errors | 400, 401, 403, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `expires_in_minutes` | integer or null | no | 0 to 525600 | 0 never expires. Default auth.login_token_ttl_seconds for a link that works once, auth.multi_use_login_token_ttl_seconds otherwise. |
| `max_uses` | integer or null | no | 0 to 1000 | Sign-ins the link allows: 1-1000, or 0 for unlimited. Default 1. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `expires_at` | string (date-time) or null | yes |  | null when it never expires. |
| `expires_in_seconds` | integer | yes |  | 0 when it never expires. |
| `login_path` | string | yes |  | Path of the login link. A credential: treat it like a password. |
| `max_uses` | integer | yes |  | 0 when unlimited. |
| `unlimited` | boolean | yes |  |  |

### POST /api/account/login-link/cancel

Stop your own login link working

Void your account's live login link without making a new one. Devices it already signed in stay signed in. Answers with removed: 0 or 1.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`cancel_my_login_link`](mcp.md#cancel_my_login_link) |
| Errors | 400, 401, 403, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ok` | boolean | yes |  |  |
| `removed` | integer | yes |  | Links removed: 0 or 1. |

### POST /api/account/password

Set or clear your password

|  |  |
|---|---|
| Who may call | browser session only, anyone signed in |
| Errors | 400, 401, 403, 404, 409, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `code` | string | no |  |  |
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `password_digest` | string | yes |  |  |
| `username` | string | yes |  |  |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `has_password` | boolean | yes |  |  |
| `ok` | boolean | yes |  |  |

### POST /api/account/pin

Set or clear your PIN

|  |  |
|---|---|
| Who may call | browser session only, anyone signed in |
| Errors | 400, 401, 403, 404, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `pin` | string | yes |  |  |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `has_pin` | boolean | yes |  |  |
| `ok` | boolean | yes |  |  |

### POST /api/account/rename

Rename your account

Change your own display name (1-80 characters). expect, when given, is the name you think it has now; if someone changed it meanwhile the rename is refused with the current name, so nothing is overwritten unseen.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`rename_account`](mcp.md#rename_account) |
| Errors | 400, 401, 403, 409, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `display_name` | string | yes | 1 to 80 characters |  |
| `expect` | string or null | no |  |  |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `display_name` | string | yes |  |  |
| `ok` | boolean | yes |  |  |

### GET /api/account/sessions

Your signed-in devices

Where your account is signed in, a page at a time: id, when it started and was last seen, the browser, and the name you gave it. Through an API key no device is current. next is the offset of the following page, or null on the last one.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`list_my_sessions`](mcp.md#list_my_sessions) |
| Errors | 400, 401, 403, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `limit` | query | integer | no | 1 to 1000; default `200` | Rows to return. Default 200. |
| `offset` | query | integer | no | at least 0 | Rows to skip: the next value of the previous page. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `next` | integer or null | yes |  | Offset of the next page, or null on the last one. |
| `sessions` | array of [`Session`](#session) | yes |  |  |
| `total` | integer | yes |  |  |

### POST /api/account/sessions/revoke-others

Sign out every other device

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`revoke_my_other_sessions`](mcp.md#revoke_my_other_sessions) |
| Errors | 400, 401, 403, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ok` | boolean | yes |  |  |
| `removed` | integer | yes |  |  |

### POST /api/account/sessions/{session_id}/label

Name one of your devices

Give one of your devices a name (at most 80 characters; empty clears it). expect, when given, is the name you think it has now.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`label_my_session`](mcp.md#label_my_session) |
| Errors | 400, 401, 403, 404, 409, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `session_id` | path | string | yes |  | The device's id, from GET /api/account/sessions or GET /api/admin/users/{user_id}/sessions (list_my_sessions or admin_list_user_sessions over MCP). |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `expect` | string or null | no |  | The name you think it has. Answers 409 if it has another. |
| `label` | string | yes | at most 80 characters | At most 80 characters. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `label` | string | yes |  |  |
| `ok` | boolean | yes |  |  |

### POST /api/account/sessions/{session_id}/revoke

Sign out one of your devices

End one of your signed-in sessions; that browser has to sign in again.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`revoke_my_session`](mcp.md#revoke_my_session) |
| Errors | 400, 401, 403, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `session_id` | path | string | yes |  | The device's id, from GET /api/account/sessions or GET /api/admin/users/{user_id}/sessions (list_my_sessions or admin_list_user_sessions over MCP). |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ok` | boolean | yes |  |  |

### POST /api/account/shortcuts

Change your keyboard shortcuts

Replace your changed keyboard shortcuts: action name to binding, such as "search": "Mod+K" (Mod is Cmd on a Mac, Ctrl elsewhere). Send the whole set; an empty binding switches a key off, and {} puts every key back to its default.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`set_shortcuts`](mcp.md#set_shortcuts) |
| Errors | 400, 401, 403, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `shortcuts` | map of string | yes |  | Action name to binding, such as "search": "Mod+K". Mod is Cmd on a Mac and Ctrl elsewhere. Only changed shortcuts are listed; an empty binding switches that key off. Replaces the whole set; {} puts every key back to its default. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ok` | boolean | yes |  |  |
| `shortcuts` | map of string | yes |  |  |

### POST /api/account/theme

Pick your theme

Switch to another theme from your list (or the defaults), by its id.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`set_theme`](mcp.md#set_theme) |
| Errors | 400, 401, 403, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `theme_id` | string | yes |  | A theme's id. Empty for the first in the list. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ok` | boolean | yes |  |  |
| `theme_id` | string | yes |  |  |

### POST /api/account/themes

Replace your own themes

Replace your whole list of color themes (1 to 40) and pick the one you use. themes: null goes back to following the app's defaults. A theme is the Theme schema in the API reference (config/api.json): id, name, mode light|dark, accent, second, and optional colors as #rrggbb.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`set_themes`](mcp.md#set_themes) |
| Errors | 400, 401, 403, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `builtins` | integer | no |  | Which built-in themes this list has seen: the highest since in Theme.builtIn (static/js/theme.js) when it was saved. Built-in themes added after that join the list the browser shows. Left out: 0, the first ones. |
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `theme_id` | string | no |  | The theme you use. |
| `themes` | array of [`Theme`](#theme) or null | no |  | Your whole list, 1 to 40 themes. null goes back to following the app's defaults. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ok` | boolean | yes |  |  |
| `theme_id` | string | yes |  |  |
| `themes` | array of [`Theme`](#theme) or null | yes |  | What you now see; null while the built-in themes apply. |
| `themes_builtins` | integer | yes |  | Which built-in themes that list has seen (see builtins on POST /api/account/themes). |
| `themes_custom` | boolean | yes |  |  |

### POST /api/account/two-factor/confirm

Turn two-factor on

|  |  |
|---|---|
| Who may call | browser session only, anyone signed in |
| Errors | 400, 401, 403, 404, 409, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `code` | string | yes |  |  |
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `recovery_codes` | array of string | yes |  |  |

### POST /api/account/two-factor/disable

Turn two-factor off

|  |  |
|---|---|
| Who may call | browser session only, anyone signed in |
| Errors | 400, 401, 403, 404, 409, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `code` | string | yes |  |  |
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ok` | boolean | yes |  |  |

### POST /api/account/two-factor/start

Begin two-factor setup

|  |  |
|---|---|
| Who may call | browser session only, anyone signed in |
| Errors | 400, 401, 403, 404, 409, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `secret` | string | yes |  |  |

### GET /api/account/view-links

Your view links

|  |  |
|---|---|
| Who may call | browser session only, anyone signed in |
| Errors | 401, 403, 429, 503 |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `links` | array of [`ViewLink`](#viewlink) | yes |  | Newest first, revoked and expired ones included for 30 days. |

### POST /api/account/view-links

Make a view link to your account

A link that shows your account to whoever opens it, read-only, with no sign-in. It lasts 7 days and any number of visits unless you say otherwise. The path is shown only now.

|  |  |
|---|---|
| Who may call | browser session only, anyone signed in |
| Errors | 400, 401, 403, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `auto_open` | boolean | no |  | Open the view as soon as the link is visited, without the visitor pressing Open view. Needs max_uses 0 (unlimited). Default false. |
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `expires_in_minutes` | integer or null | no | 0 to 525600 | 0 never expires. Default 10080 (7 days). |
| `label` | string | no | at most 80 characters | What the link is for, shown in the list of links. At most 80 characters. |
| `max_uses` | integer or null | no | 0 to 1000 | Visits the link allows: 1-1000, or 0 (the default) for unlimited. |
| `show_banner` | boolean | no |  | Show the visitor a banner saying whose account this is, read-only, with a Stop viewing button. Default false: the view is read-only either way, with nothing saying so. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `link` | [`ViewLink`](#viewlink) | yes |  |  |
| `view_path` | string | yes |  | Path of the view link. Anyone holding it sees the account read-only: treat it like a password. Shown only now. |

### POST /api/account/view-links/{link_id}/revoke

Stop one of your view links

The link stops working, and every view it has open ends.

|  |  |
|---|---|
| Who may call | browser session only, anyone signed in |
| Errors | 400, 401, 403, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `link_id` | path | string | yes | 1 to 64 characters | The link's id, from the list of the account's view links. |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ended` | integer | yes |  | Views it had open, now ended. |
| `link` | [`ViewLink`](#viewlink) | yes |  |  |

### POST /api/bulk/account/sessions/revoke

Sign out one of your devices, for many at once

Runs POST /api/account/sessions/{session_id}/revoke once per item: items holds each one's id and fields, shared the fields they have in common (an item's own win). Each runs as that route would, in order, and one failing does not stop the rest; the reply says how each went. At most 100 items.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`revoke_my_session_bulk`](mcp.md#revoke_my_session_bulk) |
| Errors | 400, 401, 403, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `items` | array of object | yes |  | One entry per thing to change: its id, and any field that differs from shared. |
| `items[].session_id` | string | yes |  | The device's id, from GET /api/account/sessions or GET /api/admin/users/{user_id}/sessions (list_my_sessions or admin_list_user_sessions over MCP). |
| `shared` | object | no |  | Fields every item gets, unless the item sets its own. |

**Reply 200**: Success

[`BulkReply`](#bulkreply).

### GET /api/changes

Hear when what a page shows has changed

|  |  |
|---|---|
| Who may call | browser session only, anyone signed in |
| Errors | 400, 401, 403, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `topics` | query | string | no |  | The topics this page watches, comma-separated: lower-case words like jobs or files, at most 32. |

**Reply 200**: Success

Text, as `text/event-stream`.

### GET /api/language

The UI's text

|  |  |
|---|---|
| Who may call | anyone |
| Errors | 429, 503 |

**Reply 200**: Success

An empty object.

### POST /api/logout

Sign out

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | None, HTTP only: Ends a browser session; a key has none to end. |
| Errors | 400, 401, 403, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ok` | boolean | yes |  |  |

### POST /api/logs/events

Record what happened on the page

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | None, HTTP only: The browser's own activity reports (track.js), not an action. |
| Errors | 400, 401, 403, 404, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `events` | array of object | yes |  |  |
| `tab` | string | yes |  |  |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `accepted` | integer | yes |  |  |

### GET /api/me

Who am I

The account this API key belongs to, the role it acts with (role -- never higher than the key's own scope), and the account's own role.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`whoami`](mcp.md#whoami) |
| Errors | 401, 429, 503 |

**Reply 200**: Success

[`Me`](#me).

### GET /api/team

List team

People with an active account, a page at a time: id and display name.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`list_team`](mcp.md#list_team) |
| Errors | 400, 401, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `limit` | query | integer | no | 1 to 1000; default `200` | Rows to return. Default 200. |
| `offset` | query | integer | no | at least 0 | Rows to skip: the next value of the previous page. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `members` | array of [`Member`](#member) | yes |  |  |
| `next` | integer or null | yes |  | Offset of the next page, or null on the last one. |
| `total` | integer | yes |  |  |

## Sign-in

| Method | Path | Summary | Who may call |
|---|---|---|---|
| POST | [`/api/login`](#post-apilogin) | Redeem a login link | anyone |
| GET | [`/api/login/options`](#get-apiloginoptions) | What sign-in offers | anyone |
| POST | [`/api/login/password`](#post-apiloginpassword) | Sign in with a password | anyone |
| POST | [`/api/login/two-factor`](#post-apilogintwo-factor) | Finish a sign-in with a code | anyone |
| POST | [`/api/view`](#post-apiview) | Open a view link | anyone |

### POST /api/login

Redeem a login link

|  |  |
|---|---|
| Who may call | anyone |
| Errors | 400, 403, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `credential` | string | yes |  |  |

**Reply 200**: Success

[`SignIn`](#signin).

### GET /api/login/options

What sign-in offers

|  |  |
|---|---|
| Who may call | anyone |
| Errors | 429, 503 |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `passwords` | boolean | yes |  |  |
| `salt` | string | no |  |  |
| `two_factor` | boolean | yes |  |  |

### POST /api/login/password

Sign in with a password

|  |  |
|---|---|
| Who may call | anyone |
| Errors | 400, 403, 404, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `password_digest` | string | yes |  |  |
| `username` | string | yes |  |  |

**Reply 200**: Success

[`SignIn`](#signin).

### POST /api/login/two-factor

Finish a sign-in with a code

|  |  |
|---|---|
| Who may call | anyone |
| Errors | 400, 403, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `challenge` | string | yes |  |  |
| `code` | string | yes |  |  |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ok` | boolean | yes |  |  |

### POST /api/view

Open a view link

Opens the account a view link shows, read-only, in this browser. Any session the browser held ends first. A view never asks for a two-factor code: it can change nothing. With auto, a link made without auto_open answers 409 and spends nothing.

|  |  |
|---|---|
| Who may call | anyone |
| Errors | 400, 403, 409, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `auto` | boolean | no |  |  |
| `credential` | string | yes |  |  |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ok` | boolean | yes |  |  |

## API keys

| Method | Path | Summary | Who may call |
|---|---|---|---|
| GET | [`/api/admin/keys`](#get-apiadminkeys) | Every key in the app | browser session only, admins |
| POST | [`/api/admin/keys`](#post-apiadminkeys) | Create a key that acts as someone else | browser session only, admins |
| POST | [`/api/admin/keys/{key_id}/delete`](#post-apiadminkeyskey_iddelete) | Delete anyone's key | browser session only, admins |
| POST | [`/api/admin/keys/{key_id}/expiry`](#post-apiadminkeyskey_idexpiry) | Change when anyone's key expires | browser session only, admins |
| POST | [`/api/admin/keys/{key_id}/rename`](#post-apiadminkeyskey_idrename) | Rename anyone's key | browser session only, admins |
| POST | [`/api/admin/keys/{key_id}/restore`](#post-apiadminkeyskey_idrestore) | Undo deleting anyone's key | browser session only, admins |
| POST | [`/api/admin/keys/{key_id}/revoke`](#post-apiadminkeyskey_idrevoke) | Revoke anyone's key | browser session or API key, admins |
| GET | [`/api/admin/users/{user_id}/keys`](#get-apiadminusersuser_idkeys) | An account's keys | browser session or API key, admins |
| POST | [`/api/admin/users/{user_id}/keys`](#post-apiadminusersuser_idkeys) | Make a key for an account | browser session or API key, admins |
| GET | [`/api/keys`](#get-apikeys) | Your API keys | browser session only, anyone signed in |
| POST | [`/api/keys`](#post-apikeys) | Create an API key | browser session only, anyone signed in |
| POST | [`/api/keys/self/mint`](#post-apikeysselfmint) | Make a short-lived key for an agent | API key only, anyone signed in |
| POST | [`/api/keys/self/revoke`](#post-apikeysselfrevoke) | Revoke the calling key | API key only, anyone signed in |
| POST | [`/api/keys/self/rotate`](#post-apikeysselfrotate) | Rotate the calling key | API key only, anyone signed in |
| POST | [`/api/keys/{key_id}/delete`](#post-apikeyskey_iddelete) | Delete one of your keys | browser session only, anyone signed in |
| POST | [`/api/keys/{key_id}/expiry`](#post-apikeyskey_idexpiry) | Change when one of your keys expires | browser session only, anyone signed in |
| POST | [`/api/keys/{key_id}/mint-keys`](#post-apikeyskey_idmint-keys) | Let one of your keys make keys | browser session only, anyone signed in |
| POST | [`/api/keys/{key_id}/rename`](#post-apikeyskey_idrename) | Rename one of your keys | browser session only, anyone signed in |
| POST | [`/api/keys/{key_id}/restore`](#post-apikeyskey_idrestore) | Undo deleting one of your keys | browser session only, anyone signed in |
| POST | [`/api/keys/{key_id}/revoke`](#post-apikeyskey_idrevoke) | Revoke one of your keys | browser session only, anyone signed in |
| POST | [`/api/keys/{key_id}/rotate`](#post-apikeyskey_idrotate) | Rotate one of your keys | browser session only, anyone signed in |
| POST | [`/api/keys/{key_id}/sign-in`](#post-apikeyskey_idsign-in) | Let one of your keys make sign-in links | browser session only, anyone signed in |

### GET /api/admin/keys

Every key in the app

|  |  |
|---|---|
| Who may call | browser session only, admins |
| Errors | 400, 401, 403, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `limit` | query | integer | no | 1 to 1000; default `200` | Rows to return. Default 200. |
| `offset` | query | integer | no | at least 0 | Rows to skip: the next value of the previous page. |
| `q` | query | string | no |  | Keep keys whose name or owner contains this, in any case. |
| `live` | query | string | no | one of `true` | Leave out revoked and expired keys. |
| `sort` | query | string | no | one of `display_name`, `name`, `role`, `last_used_at`, `expires_at`, `created_at` | Field to sort the whole list by. Rows without it go last. |
| `dir` | query | string | no | one of `asc`, `desc` | Default asc. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `keys` | array of [`APIKey`](#apikey) | yes |  |  |
| `next` | integer or null | yes |  | Offset of the next page, or null on the last one. |
| `total` | integer | yes |  |  |

### POST /api/admin/keys

Create a key that acts as someone else

Any admin may do this for an ordinary user, and only the owner for another admin. Nobody may do it for the owner. The key records who made it and shows that to the person it acts as.

|  |  |
|---|---|
| Who may call | browser session only, admins |
| Errors | 400, 401, 403, 404, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `expires_in_days` | integer or null | no | 0 to 3650 | Absent or null: the configured default. 0: never expires. |
| `name` | string | yes | 1 to 80 characters |  |
| `role` | string | no | one of `admin`, `user`, `viewer`; default `user` |  |
| `user_id` | integer | yes | at least 1 |  |

**Reply 201**: Success

[`NewAPIKey`](#newapikey).

### POST /api/admin/keys/{key_id}/delete

Delete anyone's key

|  |  |
|---|---|
| Who may call | browser session only, admins |
| Errors | 400, 401, 403, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `key_id` | path | string | yes |  | The key's id, from GET /api/keys (GET /api/admin/keys for anyone's). |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ok` | boolean | yes |  |  |

### POST /api/admin/keys/{key_id}/expiry

Change when anyone's key expires

|  |  |
|---|---|
| Who may call | browser session only, admins |
| Errors | 400, 401, 403, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `key_id` | path | string | yes |  | The key's id, from GET /api/keys (GET /api/admin/keys for anyone's). |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `expires_in_days` | integer | yes | 0 to 3650 | Counted from now. 0 means it never expires. |

**Reply 200**: Success

[`APIKey`](#apikey).

### POST /api/admin/keys/{key_id}/rename

Rename anyone's key

|  |  |
|---|---|
| Who may call | browser session only, admins |
| Errors | 400, 401, 403, 404, 409, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `key_id` | path | string | yes |  | The key's id, from GET /api/keys (GET /api/admin/keys for anyone's). |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `expect` | string or null | no |  | The name you think it has. Answers 409 if it has another. |
| `name` | string | yes | 1 to 80 characters | 1-80 characters. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `name` | string | yes |  |  |
| `ok` | boolean | yes |  |  |

### POST /api/admin/keys/{key_id}/restore

Undo deleting anyone's key

|  |  |
|---|---|
| Who may call | browser session only, admins |
| Errors | 400, 401, 403, 404, 409, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `key_id` | path | string | yes |  | The key's id, from GET /api/keys (GET /api/admin/keys for anyone's). |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |

**Reply 200**: Success

[`APIKey`](#apikey).

### POST /api/admin/keys/{key_id}/revoke

Revoke anyone's key

Stops the key at once, and every key it made, down the chain. Needs a browser session or a key with may_mint_keys (any other key gets 403 key_minting_off), which may not revoke the owner's keys.

|  |  |
|---|---|
| Who may call | browser session or API key, admins |
| MCP tool | None, HTTP only: Manages API keys, which no MCP tool does. |
| Errors | 400, 401, 403, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `key_id` | path | string | yes |  | The key's id, from GET /api/keys (GET /api/admin/keys for anyone's). |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ok` | boolean | yes |  |  |

### GET /api/admin/users/{user_id}/keys

An account's keys

One account's keys, revoked and expired ones included, newest first. Each row says which key minted it (minted_by_key, empty when a person made it). Needs a browser session or a key with may_mint_keys; any other key gets 403 key_minting_off. Follows the owner ladder: nobody lists the owner's keys this way, and only the owner lists another admin's.

|  |  |
|---|---|
| Who may call | browser session or API key, admins |
| MCP tool | None, HTTP only: Manages API keys, which no MCP tool does. |
| Errors | 400, 401, 403, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `user_id` | path | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `keys` | array of [`APIKey`](#apikey) | yes |  |  |

### POST /api/admin/users/{user_id}/keys

Make a key for an account

Needs a browser session or a key the owner allowed to make keys (may_mint_keys); any other key gets 403 key_minting_off. The role is capped at the account's own; expires_in_days is required (1-365). Never for the owner. The new key records the key that made it, can never make keys or sign-in links itself, and is revoked when that key is revoked or deleted. Answers with the key and its credential, shown only now.

|  |  |
|---|---|
| Who may call | browser session or API key, admins |
| MCP tool | None, HTTP only: Makes an API key, which no MCP tool does. |
| Errors | 400, 401, 403, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `user_id` | path | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `expires_in_days` | integer | yes | 1 to 365 | Required: 1-365. A minted key always expires. |
| `name` | string | yes | 1 to 80 characters |  |
| `role` | string | yes | one of `admin`, `user`, `viewer` | Capped at the account's own role. |

**Reply 201**: Success

[`NewAPIKey`](#newapikey).

### GET /api/keys

Your API keys

|  |  |
|---|---|
| Who may call | browser session only, anyone signed in |
| Errors | 400, 401, 403, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `limit` | query | integer | no | 1 to 1000; default `200` | Rows to return. Default 200. |
| `offset` | query | integer | no | at least 0 | Rows to skip: the next value of the previous page. |
| `q` | query | string | no |  | Keep keys whose name contains this, in any case. |
| `live` | query | string | no | one of `true` | Leave out revoked and expired keys. |
| `sort` | query | string | no | one of `name`, `role`, `last_used_at`, `expires_at`, `created_at` | Field to sort the whole list by. Rows without it go last. |
| `dir` | query | string | no | one of `asc`, `desc` | Default asc. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `keys` | array of [`APIKey`](#apikey) | yes |  |  |
| `next` | integer or null | yes |  | Offset of the next page, or null on the last one. |
| `total` | integer | yes |  |  |

### POST /api/keys

Create an API key

|  |  |
|---|---|
| Who may call | browser session only, anyone signed in |
| Errors | 400, 401, 403, 404, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `expires_in_days` | integer or null | no | 0 to 3650 | Absent or null: the configured default. 0: never expires. |
| `name` | string | yes | 1 to 80 characters |  |
| `role` | string | no | one of `admin`, `user`, `viewer`; default `user` |  |

**Reply 201**: Success

[`NewAPIKey`](#newapikey).

### POST /api/keys/self/mint

Make a short-lived key for an agent

Makes an agent key: acts as the same account as the calling key, an hour by default (expires_in_minutes, 1-1440, never past the calling key's expiry), with the calling key's role or a lower one. Use it to call this HTTP API directly, with Authorization: Bearer <credential>, for bulk work, large data or a route that has no MCP tool. It is revoked with the calling key, cannot make agent keys itself, and a key holds at most 5 live ones. Answers the key and its credential (shown only now), the server's base_url, the API reference's address and the address that revokes it.

|  |  |
|---|---|
| Who may call | API key only, anyone signed in |
| MCP tool | [`mint_api_key`](mcp.md#mint_api_key) |
| Errors | 400, 401, 403, 404, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `expires_in_minutes` | integer or null | no | 1 to 1440 | 1-1440 (24 hours). Default 60. Never later than the calling key's own expiry. |
| `name` | string | no | at most 80 characters | A label for the key list. Default: Agent key. |
| `role` | string | no | one of `admin`, `user`, `viewer` | Default: the calling key's role. May be lower, never higher. |

**Reply 201**: Success

[`AgentKey`](#agentkey).

### POST /api/keys/self/revoke

Revoke the calling key

Revokes the calling key at once, with the keys, login links and invite links it made. A viewer key may call it.

|  |  |
|---|---|
| Who may call | API key only, anyone signed in |
| MCP tool | None, HTTP only: Revokes the calling key: over MCP it would end the connection's own key. |
| Errors | 400, 401, 403, 404, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ok` | boolean | yes |  |  |

### POST /api/keys/self/rotate

Rotate the calling key

Gives the calling key a new secret and answers its new credential, shown only now. The old secret stops working at once. The key's id, name, role, grants, lineage and expiry stay as they are, so the keys and links it made keep working; rotating never extends the expiry. A viewer key may call it.

|  |  |
|---|---|
| Who may call | API key only, anyone signed in |
| MCP tool | None, HTTP only: Makes an API key's credential, which no MCP tool does. |
| Errors | 400, 401, 403, 404, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |

**Reply 200**: Success

[`RotatedKey`](#rotatedkey).

### POST /api/keys/{key_id}/delete

Delete one of your keys

|  |  |
|---|---|
| Who may call | browser session only, anyone signed in |
| Errors | 400, 401, 403, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `key_id` | path | string | yes |  | The key's id, from GET /api/keys (GET /api/admin/keys for anyone's). |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ok` | boolean | yes |  |  |

### POST /api/keys/{key_id}/expiry

Change when one of your keys expires

|  |  |
|---|---|
| Who may call | browser session only, anyone signed in |
| Errors | 400, 401, 403, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `key_id` | path | string | yes |  | The key's id, from GET /api/keys (GET /api/admin/keys for anyone's). |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `expires_in_days` | integer | yes | 0 to 3650 | Counted from now. 0 means it never expires. |

**Reply 200**: Success

[`APIKey`](#apikey).

### POST /api/keys/{key_id}/mint-keys

Let one of your keys make keys

The owner or an instance admin, on one of your own admin-role keys. When on, the key may make keys for other accounts (never the owner's) through POST /api/admin/users/{user_id}/keys, list them, and revoke them. Each key it makes records it, and revoking or deleting this key revokes them all.

|  |  |
|---|---|
| Who may call | browser session only, anyone signed in |
| Errors | 400, 401, 403, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `key_id` | path | string | yes |  | The key's id, from GET /api/keys (GET /api/admin/keys for anyone's). |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `may_mint_keys` | boolean | yes |  | true lets this key make, list and revoke other accounts' keys, each recording this key and revoked with it. |

**Reply 200**: Success

[`APIKey`](#apikey).

### POST /api/keys/{key_id}/rename

Rename one of your keys

|  |  |
|---|---|
| Who may call | browser session only, anyone signed in |
| Errors | 400, 401, 403, 404, 409, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `key_id` | path | string | yes |  | The key's id, from GET /api/keys (GET /api/admin/keys for anyone's). |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `expect` | string or null | no |  | The name you think it has. Answers 409 if it has another. |
| `name` | string | yes | 1 to 80 characters | 1-80 characters. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `name` | string | yes |  |  |
| `ok` | boolean | yes |  |  |

### POST /api/keys/{key_id}/restore

Undo deleting one of your keys

|  |  |
|---|---|
| Who may call | browser session only, anyone signed in |
| Errors | 400, 401, 403, 404, 409, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `key_id` | path | string | yes |  | The key's id, from GET /api/keys (GET /api/admin/keys for anyone's). |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |

**Reply 200**: Success

[`APIKey`](#apikey).

### POST /api/keys/{key_id}/revoke

Revoke one of your keys

|  |  |
|---|---|
| Who may call | browser session only, anyone signed in |
| Errors | 400, 401, 403, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `key_id` | path | string | yes |  | The key's id, from GET /api/keys (GET /api/admin/keys for anyone's). |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ok` | boolean | yes |  |  |

### POST /api/keys/{key_id}/rotate

Rotate one of your keys

The owner only: gives one of the owner's own keys a new secret and answers its new credential, shown only now. The old secret stops working at once; nothing else about the key changes.

|  |  |
|---|---|
| Who may call | browser session only, anyone signed in |
| Errors | 400, 401, 403, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `key_id` | path | string | yes |  | The key's id, from GET /api/keys (GET /api/admin/keys for anyone's). |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |

**Reply 200**: Success

[`RotatedKey`](#rotatedkey).

### POST /api/keys/{key_id}/sign-in

Let one of your keys make sign-in links

Off by default. When on, the key may ask POST /api/account/login-link for a link that signs your account in on a browser, which then can do everything you can, including what keys may not. The link works once, for at most 15 minutes.

|  |  |
|---|---|
| Who may call | browser session only, anyone signed in |
| Errors | 400, 401, 403, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `key_id` | path | string | yes |  | The key's id, from GET /api/keys (GET /api/admin/keys for anyone's). |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `may_sign_in` | boolean | yes |  | true lets the key make a login link for your account: one that works once, for at most 15 minutes. |

**Reply 200**: Success

[`APIKey`](#apikey).

## Files

| Method | Path | Summary | Who may call |
|---|---|---|---|
| GET | [`/api/account/storage`](#get-apiaccountstorage) | Your storage | browser session or API key, anyone signed in |
| GET | [`/api/admin/files`](#get-apiadminfiles) | List everyone's files | browser session or API key, admins |
| POST | [`/api/admin/files/{file_id}/delete`](#post-apiadminfilesfile_iddelete) | Delete anyone's file | browser session only, admins |
| GET | [`/api/admin/files/{file_id}/download`](#get-apiadminfilesfile_iddownload) | Download anyone's file | browser session only, admins |
| POST | [`/api/admin/files/{file_id}/rename`](#post-apiadminfilesfile_idrename) | Rename any file | browser session only, admins |
| POST | [`/api/admin/files/{file_id}/restore`](#post-apiadminfilesfile_idrestore) | Put back a deleted file | browser session only, admins |
| GET | [`/api/admin/storage`](#get-apiadminstorage) | Storage for everyone | browser session or API key, admins |
| POST | [`/api/bulk/files/delete`](#post-apibulkfilesdelete) | Delete a file, for many at once | browser session or API key, anyone signed in |
| POST | [`/api/bulk/files/restore`](#post-apibulkfilesrestore) | Restore a deleted file, for many at once | browser session or API key, anyone signed in |
| GET | [`/api/files`](#get-apifiles) | List your files | browser session or API key, anyone signed in |
| POST | [`/api/files`](#post-apifiles) | Start an upload | browser session or API key, anyone signed in |
| GET | [`/api/files/{file_id}`](#get-apifilesfile_id) | One of your files | browser session or API key, anyone signed in |
| POST | [`/api/files/{file_id}/chunks/{index}`](#post-apifilesfile_idchunksindex) | Send the next piece of an upload | browser session or API key, anyone signed in |
| POST | [`/api/files/{file_id}/delete`](#post-apifilesfile_iddelete) | Delete a file | browser session or API key, anyone signed in |
| GET | [`/api/files/{file_id}/download`](#get-apifilesfile_iddownload) | Download one of your files | browser session or API key, anyone signed in |
| POST | [`/api/files/{file_id}/finish`](#post-apifilesfile_idfinish) | Finish an upload | browser session or API key, anyone signed in |
| POST | [`/api/files/{file_id}/rename`](#post-apifilesfile_idrename) | Rename a file | browser session or API key, anyone signed in |
| POST | [`/api/files/{file_id}/restore`](#post-apifilesfile_idrestore) | Restore a deleted file | browser session or API key, anyone signed in |

### GET /api/account/storage

Your storage

How many bytes your files use, and your quota (files.quota_bytes_per_user, always above 0).

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`my_storage`](mcp.md#my_storage) |
| Errors | 401, 404, 429, 503 |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `quota_bytes` | integer | yes |  |  |
| `used_bytes` | integer | yes |  |  |

### GET /api/admin/files

List everyone's files

Every account's files, a page at a time, with whose each one is (user_id, user_name). next is the offset of the following page, or null on the last one.

|  |  |
|---|---|
| Who may call | browser session or API key, admins |
| MCP tool | [`admin_list_files`](mcp.md#admin_list_files) |
| Errors | 400, 401, 403, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `limit` | query | integer | no | 1 to 1000; default `200` | Rows to return. Default 200. |
| `offset` | query | integer | no | at least 0 | Rows to skip: the next value of the previous page. |
| `q` | query | string | no |  | Keep files whose name or owner contains this, in any case. |
| `sort` | query | string | no | one of `name`, `user_name`, `size`, `created_at` | Field to sort the whole list by. Rows without it go last. |
| `dir` | query | string | no | one of `asc`, `desc` | Default asc. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `files` | array of object | yes |  |  |
| `files[].chunks` | integer | yes |  |  |
| `files[].created_at` | string (date-time) | yes |  |  |
| `files[].id` | string | yes |  |  |
| `files[].name` | string | yes |  |  |
| `files[].received` | integer | yes |  |  |
| `files[].size` | integer | yes |  |  |
| `files[].state` | string | yes | one of `uploading`, `ready` |  |
| `files[].type` | string | yes |  |  |
| `files[].user_id` | integer | yes |  |  |
| `files[].user_name` | string | yes |  |  |
| `next` | integer or null | yes |  | Offset of the next page, or null on the last one. |
| `total` | integer | yes |  |  |

### POST /api/admin/files/{file_id}/delete

Delete anyone's file

|  |  |
|---|---|
| Who may call | browser session only, admins |
| Errors | 400, 401, 403, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `file_id` | path | string | yes |  | The file's id, from GET /api/admin/files (admin_list_files over MCP). |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ok` | boolean | yes |  |  |

### GET /api/admin/files/{file_id}/download

Download anyone's file

Written to the activity log when the file is someone else's.

|  |  |
|---|---|
| Who may call | browser session only, admins |
| Errors | 400, 401, 403, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `file_id` | path | string | yes |  | The file's id, from GET /api/admin/files (admin_list_files over MCP). |

**Reply 200**: The file, always as an attachment

Raw bytes, as `application/octet-stream`.

### POST /api/admin/files/{file_id}/rename

Rename any file

|  |  |
|---|---|
| Who may call | browser session only, admins |
| Errors | 400, 401, 403, 404, 409, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `file_id` | path | string | yes |  | The file's id, from GET /api/admin/files (admin_list_files over MCP). |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `expect` | string or null | no |  | The name you think it has. Answers 409 if it has another. |
| `name` | string | yes |  | Cleaned like an upload's name. 1-255 bytes. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `name` | string | yes |  | As stored. |
| `ok` | boolean | yes |  |  |

### POST /api/admin/files/{file_id}/restore

Put back a deleted file

|  |  |
|---|---|
| Who may call | browser session only, admins |
| Errors | 400, 401, 403, 404, 409, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `file_id` | path | string | yes |  | The file's id, from GET /api/admin/files (admin_list_files over MCP). |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |

**Reply 200**: Success

[`File`](#file).

### GET /api/admin/storage

Storage for everyone

How many bytes everyone's files use together, and this instance's storage limit (0 for none).

|  |  |
|---|---|
| Who may call | browser session or API key, admins |
| MCP tool | [`admin_storage`](mcp.md#admin_storage) |
| Errors | 401, 403, 404, 429, 503 |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `quota_bytes` | integer | yes |  | The instance's storage limit, or 0 for none. |
| `used_bytes` | integer | yes |  |  |

### POST /api/bulk/files/delete

Delete a file, for many at once

Runs POST /api/files/{file_id}/delete once per item: items holds each one's id and fields, shared the fields they have in common (an item's own win). Each runs as that route would, in order, and one failing does not stop the rest; the reply says how each went. At most 100 items.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`files_delete_bulk`](mcp.md#files_delete_bulk) |
| Errors | 400, 401, 403, 404, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `items` | array of object | yes |  | One entry per thing to change: its id, and any field that differs from shared. |
| `items[].file_id` | string | yes |  | The file's id, from GET /api/files (files_list over MCP). |
| `shared` | object | no |  | Fields every item gets, unless the item sets its own. |

**Reply 200**: Success

[`BulkReply`](#bulkreply).

### POST /api/bulk/files/restore

Restore a deleted file, for many at once

Runs POST /api/files/{file_id}/restore once per item: items holds each one's id and fields, shared the fields they have in common (an item's own win). Each runs as that route would, in order, and one failing does not stop the rest; the reply says how each went. At most 100 items.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`files_restore_bulk`](mcp.md#files_restore_bulk) |
| Errors | 400, 401, 403, 404, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `items` | array of object | yes |  | One entry per thing to change: its id, and any field that differs from shared. |
| `items[].file_id` | string | yes |  | The file's id, from GET /api/files (files_list over MCP). |
| `shared` | object | no |  | Fields every item gets, unless the item sets its own. |

**Reply 200**: Success

[`BulkReply`](#bulkreply).

### GET /api/files

List your files

Your uploaded files, a page at a time: id, name, type, size, state (always ready: a file still uploading is not listed) and when. next is the offset of the following page, or null on the last one.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`files_list`](mcp.md#files_list) |
| Errors | 400, 401, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `limit` | query | integer | no | 1 to 1000; default `200` | Rows to return. Default 200. |
| `offset` | query | integer | no | at least 0 | Rows to skip: the next value of the previous page. |
| `q` | query | string | no |  | Keep files whose name contains this, in any case. |
| `sort` | query | string | no | one of `name`, `size`, `created_at` | Field to sort the whole list by. Rows without it go last. |
| `dir` | query | string | no | one of `asc`, `desc` | Default asc. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `files` | array of [`File`](#file) | yes |  |  |
| `next` | integer or null | yes |  | Offset of the next page, or null on the last one. |
| `total` | integer | yes |  |  |

### POST /api/files

Start an upload

Then send each piece in order and finish. A file over files.max_file_bytes, or one that would pass files.quota_bytes_per_user, is a 409.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`files_start_upload`](mcp.md#files_start_upload) |
| Errors | 400, 401, 403, 404, 409, 413, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `name` | string | yes |  |  |
| `size` | integer | yes | at least 0 |  |
| `type` | string | no |  | Shown in the list. Downloads are always application/octet-stream. |

**Reply 201**: Created

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `chunk_bytes` | integer | yes |  | Every piece but the last is exactly this long. |
| `chunks` | integer | yes |  |  |
| `created_at` | string (date-time) | yes |  |  |
| `id` | string | yes |  |  |
| `name` | string | yes |  |  |
| `received` | integer | yes |  |  |
| `size` | integer | yes |  |  |
| `state` | string | yes | one of `uploading`, `ready` |  |
| `type` | string | yes |  |  |

### GET /api/files/{file_id}

One of your files

One file: its details, and for an unfinished upload how many pieces have arrived (received), which is where to resume.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`files_get`](mcp.md#files_get) |
| Errors | 400, 401, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `file_id` | path | string | yes |  | The file's id, from GET /api/files (files_list over MCP). |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `chunk_bytes` | integer | yes |  | Every piece but the last is exactly this long. |
| `chunks` | integer | yes |  |  |
| `created_at` | string (date-time) | yes |  |  |
| `id` | string | yes |  |  |
| `name` | string | yes |  |  |
| `received` | integer | yes |  |  |
| `size` | integer | yes |  |  |
| `state` | string | yes | one of `uploading`, `ready` |  |
| `type` | string | yes |  |  |

### POST /api/files/{file_id}/chunks/{index}

Send the next piece of an upload

The body is the raw bytes. Pieces go in order, from 0. A browser session sends its csrf token in the X-CSRF-Token header. A 409 carries received, the piece to send next. Counts against server.rate_limit_upload_max.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | None, HTTP only: File bytes: MCP messages are JSON, and clients cap their size. files_start_upload says where to send each piece, with the same key. |
| Errors | 400, 401, 403, 404, 409, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `file_id` | path | string | yes |  | The file's id, from GET /api/files (files_list over MCP). |
| `index` | path | integer | yes | at least 0 |  |
| `X-CSRF-Token` | header | string | no |  | From GET /api/me. Browser sessions only. |

**Request body**

Raw bytes, as `application/octet-stream`.

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `received` | integer | yes |  |  |

### POST /api/files/{file_id}/delete

Delete a file

Move one of your files to the bin. It can be restored for ten minutes; after that it is gone.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`files_delete`](mcp.md#files_delete) |
| Errors | 400, 401, 403, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `file_id` | path | string | yes |  | The file's id, from GET /api/files (files_list over MCP). |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ok` | boolean | yes |  |  |

### GET /api/files/{file_id}/download

Download one of your files

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`files_download_url`](mcp.md#files_download_url) |
| Errors | 400, 401, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `file_id` | path | string | yes |  | The file's id, from GET /api/files (files_list over MCP). |

**Reply 200**: The file, always as an attachment

Raw bytes, as `application/octet-stream`.

### POST /api/files/{file_id}/finish

Finish an upload

Seal an upload once every piece has arrived; the file is then ready to download. Asked again, it answers the same. If pieces are missing it says how many arrived (received).

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`files_finish_upload`](mcp.md#files_finish_upload) |
| Errors | 400, 401, 403, 404, 409, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `file_id` | path | string | yes |  | The file's id, from GET /api/files (files_list over MCP). |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |

**Reply 200**: Success

[`File`](#file).

### POST /api/files/{file_id}/rename

Rename a file

Give one of your files a new name. expect, when given, is the name you think it has now; a rename made meanwhile is refused with the current name.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`files_rename`](mcp.md#files_rename) |
| Errors | 400, 401, 403, 404, 409, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `file_id` | path | string | yes |  | The file's id, from GET /api/files (files_list over MCP). |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `expect` | string or null | no |  | The name you think it has. Answers 409 if it has another. |
| `name` | string | yes |  | Cleaned like an upload's name. 1-255 bytes. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `name` | string | yes |  | As stored. |
| `ok` | boolean | yes |  |  |

### POST /api/files/{file_id}/restore

Restore a deleted file

Bring back a file you deleted, while it is still in the bin and your storage quota has room.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`files_restore`](mcp.md#files_restore) |
| Errors | 400, 401, 403, 404, 409, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `file_id` | path | string | yes |  | The file's id, from GET /api/files (files_list over MCP). |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |

**Reply 200**: Success

[`File`](#file).

## Admin

| Method | Path | Summary | Who may call |
|---|---|---|---|
| GET | [`/api/admin/mirrors`](#get-apiadminmirrors) | Mirrors between accounts | browser session or API key, admins |
| POST | [`/api/admin/mirrors`](#post-apiadminmirrors) | Mirror one account's data into another | browser session or API key, admins |
| POST | [`/api/admin/mirrors/{mirror_id}/delete`](#post-apiadminmirrorsmirror_iddelete) | End a mirror | browser session or API key, admins |
| POST | [`/api/admin/mirrors/{mirror_id}/sync`](#post-apiadminmirrorsmirror_idsync) | Bring a mirror up to date now | browser session or API key, admins |
| GET | [`/api/admin/theme-defaults`](#get-apiadmintheme-defaults) | Default themes | browser session or API key, admins |
| POST | [`/api/admin/theme-defaults`](#post-apiadmintheme-defaults) | Replace the default themes | browser session or API key, admins |
| GET | [`/api/admin/users`](#get-apiadminusers) | List users | browser session or API key, admins |
| POST | [`/api/admin/users`](#post-apiadminusers) | Create an account | browser session or API key, admins |
| POST | [`/api/admin/users/{user_id}/cancel-login-link`](#post-apiadminusersuser_idcancel-login-link) | Stop an account's login link working | browser session or API key, admins |
| POST | [`/api/admin/users/{user_id}/copy-from`](#post-apiadminusersuser_idcopy-from) | Copy another account's data into this one | browser session or API key, admins |
| POST | [`/api/admin/users/{user_id}/delete`](#post-apiadminusersuser_iddelete) | Delete an account | browser session or API key, admins |
| POST | [`/api/admin/users/{user_id}/disabled`](#post-apiadminusersuser_iddisabled) | Disable or enable a user | browser session or API key, admins |
| POST | [`/api/admin/users/{user_id}/expiry`](#post-apiadminusersuser_idexpiry) | Set when an account expires | browser session or API key, admins |
| POST | [`/api/admin/users/{user_id}/export`](#post-apiadminusersuser_idexport) | Export an account's data to move it | browser session or API key, admins |
| POST | [`/api/admin/users/{user_id}/import`](#post-apiadminusersuser_idimport) | Import an account's data from another instance | browser session or API key, admins |
| POST | [`/api/admin/users/{user_id}/reissue-login`](#post-apiadminusersuser_idreissue-login) | A new login link for an account | browser session or API key, admins |
| POST | [`/api/admin/users/{user_id}/rename`](#post-apiadminusersuser_idrename) | Rename someone | browser session or API key, admins |
| POST | [`/api/admin/users/{user_id}/reset-two-factor`](#post-apiadminusersuser_idreset-two-factor) | Turn off an account's two-factor | browser session or API key, admins |
| POST | [`/api/admin/users/{user_id}/revoke-access`](#post-apiadminusersuser_idrevoke-access) | Revoke a user's access | browser session or API key, admins |
| POST | [`/api/admin/users/{user_id}/role`](#post-apiadminusersuser_idrole) | Change an account's role | browser session or API key, admins |
| GET | [`/api/admin/users/{user_id}/sessions`](#get-apiadminusersuser_idsessions) | An account's signed-in devices | browser session or API key, admins |
| POST | [`/api/admin/users/{user_id}/sessions/{session_id}/revoke`](#post-apiadminusersuser_idsessionssession_idrevoke) | Sign out one of an account's devices | browser session or API key, admins |
| POST | [`/api/admin/users/{user_id}/theme`](#post-apiadminusersuser_idtheme) | Give an account a theme | browser session or API key, admins |
| GET | [`/api/admin/users/{user_id}/view-links`](#get-apiadminusersuser_idview-links) | An account's view links | browser session or API key, admins |
| POST | [`/api/admin/users/{user_id}/view-links`](#post-apiadminusersuser_idview-links) | Make a view link to an account | browser session or API key, admins |
| POST | [`/api/admin/users/{user_id}/view-links/{link_id}/revoke`](#post-apiadminusersuser_idview-linkslink_idrevoke) | Stop an account's view link | browser session or API key, admins |
| POST | [`/api/bulk/admin/users/cancel-login-link`](#post-apibulkadminuserscancel-login-link) | Stop an account's login link working, for many at once | browser session or API key, admins |
| POST | [`/api/bulk/admin/users/delete`](#post-apibulkadminusersdelete) | Delete an account, for many at once | browser session or API key, admins |
| POST | [`/api/bulk/admin/users/disabled`](#post-apibulkadminusersdisabled) | Disable or enable a user, for many at once | browser session or API key, admins |
| POST | [`/api/bulk/admin/users/reset-two-factor`](#post-apibulkadminusersreset-two-factor) | Turn off an account's two-factor, for many at once | browser session or API key, admins |
| POST | [`/api/bulk/admin/users/revoke-access`](#post-apibulkadminusersrevoke-access) | Revoke a user's access, for many at once | browser session or API key, admins |
| POST | [`/api/bulk/admin/users/role`](#post-apibulkadminusersrole) | Change an account's role, for many at once | browser session or API key, admins |
| POST | [`/api/bulk/admin/users/sessions/revoke`](#post-apibulkadminuserssessionsrevoke) | Sign out one of an account's devices, for many at once | browser session or API key, admins |

### GET /api/admin/mirrors

Mirrors between accounts

Every mirror, or with user_id only those that account is on, with each one's last sync, its report and any error.

|  |  |
|---|---|
| Who may call | browser session or API key, admins |
| MCP tool | [`admin_list_mirrors`](mcp.md#admin_list_mirrors) |
| Errors | 400, 401, 403, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `user_id` | query | integer | no | at least 0 | Only the mirrors this account is on, either side. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `mirrors` | array of [`Mirror`](#mirror) | yes |  |  |

### POST /api/admin/mirrors

Mirror one account's data into another

Copies what from_user_id makes in the app to to_user_id, and keeps the copies current: new records, changes and deletes follow within about a minute. two_way mirrors to_user_id's back as well; when a record changed on both sides, the later change wins. Records that arrived through a mirror are never mirrored onward. The parts are copy-from's (themes and shortcuts are not mirrored); the refusals are copy-from's, plus 409 when the two accounts already have a mirror. The first sync runs now, and the reply carries its report.

|  |  |
|---|---|
| Who may call | browser session or API key, admins |
| MCP tool | [`admin_create_mirror`](mcp.md#admin_create_mirror) |
| Errors | 400, 401, 403, 404, 409, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `from_user_id` | integer | yes | at least 1 | The account whose data is mirrored. |
| `on_name_clash` | string | no | one of `suffix`, `merge`, `skip` | A record whose name the other account already has: suffix (the default) copies it with " (from <name>)" added; skip leaves it out. merge is suffix here. |
| `to_user_id` | integer | yes | at least 1 | The account that receives the copies. |
| `two_way` | boolean | no |  | Mirror to_user_id's data back to from_user_id too. When a record changed on both sides, the later change wins. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `mirror` | [`Mirror`](#mirror) or null | yes |  |  |

### POST /api/admin/mirrors/{mirror_id}/delete

End a mirror

The mirror stops. Its copies stay, as ordinary records of the account they are in, unless remove_copies is true.

|  |  |
|---|---|
| Who may call | browser session or API key, admins |
| MCP tool | [`admin_delete_mirror`](mcp.md#admin_delete_mirror) |
| Errors | 400, 401, 403, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `mirror_id` | path | integer | yes | at least 1 | The mirror's id, from GET /api/admin/mirrors (admin_list_mirrors over MCP). |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `remove_copies` | boolean | no |  | Delete the copies the mirror made too. Without it they stay, as ordinary records of the account they are in. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ok` | boolean | yes |  |  |
| `removed` | integer | yes |  | Copies deleted (remove_copies). |

### POST /api/admin/mirrors/{mirror_id}/sync

Bring a mirror up to date now

Runs the mirror's sync now and answers with it; the sync also runs on its own every 30 seconds or so.

|  |  |
|---|---|
| Who may call | browser session or API key, admins |
| MCP tool | [`admin_sync_mirror`](mcp.md#admin_sync_mirror) |
| Errors | 400, 401, 403, 404, 409, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `mirror_id` | path | integer | yes | at least 1 | The mirror's id, from GET /api/admin/mirrors (admin_list_mirrors over MCP). |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `mirror` | [`Mirror`](#mirror) or null | yes |  |  |

### GET /api/admin/theme-defaults

Default themes

The theme list everyone without their own list sees. themes is null while the built-in ones apply.

|  |  |
|---|---|
| Who may call | browser session or API key, admins |
| MCP tool | [`admin_get_theme_defaults`](mcp.md#admin_get_theme_defaults) |
| Errors | 401, 403, 404, 429, 503 |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `builtins` | integer | yes |  | Which built-in themes that list has seen (see builtins on POST /api/account/themes). |
| `themes` | array of [`Theme`](#theme) or null | yes |  | null while the built-in themes apply. |

### POST /api/admin/theme-defaults

Replace the default themes

Replace the theme list everyone without their own list sees, 1 to 40 themes in the Theme schema of the API reference. null puts the built-in themes back.

|  |  |
|---|---|
| Who may call | browser session or API key, admins |
| MCP tool | [`admin_set_theme_defaults`](mcp.md#admin_set_theme_defaults) |
| Errors | 400, 401, 403, 404, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `builtins` | integer | no |  | Which built-in themes this list has seen: the highest since in Theme.builtIn (static/js/theme.js) when it was saved. Built-in themes added after that join the list the browser shows. Left out: 0, the first ones. |
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `themes` | array of [`Theme`](#theme) or null | no |  | 1 to 40 themes. null goes back to the built-in ones. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `builtins` | integer | yes |  | Which built-in themes that list has seen (see builtins on POST /api/account/themes). |
| `ok` | boolean | yes |  |  |
| `themes` | array of [`Theme`](#theme) or null | yes |  |  |

### GET /api/admin/users

List users

Accounts, a page at a time, including disabled ones, with each one's role and which is the owner. next is the offset of the following page, or null on the last one.

|  |  |
|---|---|
| Who may call | browser session or API key, admins |
| MCP tool | [`admin_list_users`](mcp.md#admin_list_users) |
| Errors | 400, 401, 403, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `limit` | query | integer | no | 1 to 1000; default `200` | Rows to return. Default 200. |
| `offset` | query | integer | no | at least 0 | Rows to skip: the next value of the previous page. |
| `q` | query | string | no |  | Keep accounts whose name or username contains this, in any case. |
| `sort` | query | string | no | one of `display_name`, `role`, `disabled`, `created_at` | Field to sort the whole list by. Rows without it go last. |
| `dir` | query | string | no | one of `asc`, `desc` | Default asc. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `next` | integer or null | yes |  | Offset of the next page, or null on the last one. |
| `total` | integer | yes |  |  |
| `users` | array of [`User`](#user) | yes |  |  |

### POST /api/admin/users

Create an account

Make a new account and its first login link, to hand to the person. role is admin, user or viewer (reads only). account_expires_at, when given, is when the account stops working. Answers with user_id and the link.

|  |  |
|---|---|
| Who may call | browser session or API key, admins |
| MCP tool | [`admin_create_user`](mcp.md#admin_create_user) |
| Errors | 400, 401, 403, 409, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `account_expires_at` | string (date-time) or null | no |  | When the account stops working (RFC 3339). Left out: never. expires_in_minutes is the login link's expiry, not this. |
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `display_name` | string | yes | 1 to 80 characters |  |
| `expires_in_minutes` | integer or null | no | 0 to 525600 | 0 never expires. Default auth.login_token_ttl_seconds for a link that works once, auth.multi_use_login_token_ttl_seconds otherwise. |
| `kind` | string | no | one of `person`, `service`; default `person` | person, the default. service is refused (403 service_account): a service account is made by Connect on the owner's API keys screen. |
| `max_uses` | integer or null | no | 0 to 1000 | Sign-ins the link allows: 1-1000, or 0 for unlimited. Default 1. |
| `role` | string | yes | one of `admin`, `user`, `viewer` |  |

**Reply 201**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `expires_at` | string (date-time) or null | yes |  | null when it never expires. |
| `expires_in_seconds` | integer | yes |  | 0 when it never expires. |
| `login_path` | string | yes |  | Path of the login link. A credential: treat it like a password. |
| `max_uses` | integer | yes |  | 0 when unlimited. |
| `unlimited` | boolean | yes |  |  |
| `user_id` | integer | yes |  |  |

### POST /api/admin/users/{user_id}/cancel-login-link

Stop an account's login link working

Void an account's live login link without making a new one: a link that went somewhere it should not have.

|  |  |
|---|---|
| Who may call | browser session or API key, admins |
| MCP tool | [`admin_cancel_login_link`](mcp.md#admin_cancel_login_link) |
| Errors | 400, 401, 403, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `user_id` | path | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ok` | boolean | yes |  |  |
| `removed` | integer | yes |  | Links removed: 0 or 1. |

### POST /api/admin/users/{user_id}/copy-from

Copy another account's data into this one

Copies what from_user_id made in the app (its themes and shortcuts, its files, and the app's own records) to user_id, as new records, in one step: all of it or none. Sessions, API keys, login and invite links, webhooks, the password, the PIN and two-factor are never copied. Themes and shortcuts are copied only to an account with none of its own. 409 when either account is the owner, an owner seat or a service account; the owner rule applies to both accounts. dry_run says what would be copied and writes nothing.

|  |  |
|---|---|
| Who may call | browser session or API key, admins |
| MCP tool | [`admin_copy_user_data`](mcp.md#admin_copy_user_data) |
| Errors | 400, 401, 403, 404, 409, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `user_id` | path | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `dry_run` | boolean | no |  | Say what would be copied, and write nothing. |
| `from_user_id` | integer | yes | at least 1 | The account whose data is copied. user_id, in the path, receives the copy. |
| `on_name_clash` | string | no | one of `suffix`, `merge`, `skip` | A record whose name the target already has: suffix (the default) copies it with " (from <source's name>)" added; merge puts its items into the target's record of that name where the part supports it, and is suffix elsewhere; skip leaves it out. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `dry_run` | boolean | yes |  |  |
| `not_copied` | array of [`UserDataNotCopied`](#userdatanotcopied) | yes |  | The kinds of record this app never copies, and why: records shared between people. |
| `parts` | array of [`UserDataPart`](#userdatapart) | yes |  | What each part copied, in the order the app registered them. |

### POST /api/admin/users/{user_id}/delete

Delete an account

Remove an account for good, with its sessions, login link and API keys.

|  |  |
|---|---|
| Who may call | browser session or API key, admins |
| MCP tool | [`admin_delete_user`](mcp.md#admin_delete_user) |
| Errors | 400, 401, 403, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `user_id` | path | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `moved` | boolean | no |  | true once the account moved to another instance and the import there answered: each kind of record then removes here what the move took along (AUTH-89). |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ok` | boolean | yes |  |  |
| `removed` | [`Revoked`](#revoked) | yes |  |  |

### POST /api/admin/users/{user_id}/disabled

Disable or enable a user

Switch an account off (disabled: true) or back on (false). Disabling signs it out everywhere and voids its live login link; its API keys stop working while it is off. Reversible. The owner and your own account cannot be disabled.

|  |  |
|---|---|
| Who may call | browser session or API key, admins |
| MCP tool | [`admin_set_user_disabled`](mcp.md#admin_set_user_disabled) |
| Errors | 400, 401, 403, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `user_id` | path | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `disabled` | boolean | yes |  |  |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ok` | boolean | yes |  |  |

### POST /api/admin/users/{user_id}/expiry

Set when an account expires

expires_at is when the account stops working (RFC 3339), or null for never. Once it passes the account counts as disabled: sign-in, its sessions and its keys stop, and housekeeping disables it and revokes its access. A later expiry does not re-enable an account housekeeping already disabled. It must be in the future. The owner's account never expires, nobody sets their own, and only the owner sets an admin's.

|  |  |
|---|---|
| Who may call | browser session or API key, admins |
| MCP tool | [`admin_set_user_expiry`](mcp.md#admin_set_user_expiry) |
| Errors | 400, 401, 403, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `user_id` | path | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `expires_at` | string (date-time) or null | yes |  | When the account stops working (RFC 3339), or null for never. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `expires_at` | string (date-time) or null | yes |  | null when it never expires. |
| `ok` | boolean | yes |  |  |

### POST /api/admin/users/{user_id}/export

Export an account's data to move it

Everything the account made in the app (its themes and shortcuts, its files, and the app's own records), as one bundle for POST /api/admin/users/{user_id}/import on another instance of this app. Read from one snapshot and streamed as it is made. Sessions, API keys, login, invite and view links, webhooks, mirrors, the password, the PIN and two-factor never leave. Nothing changes here: moving is export, import, then deleting this account. The bundle holds the account's data in the clear, so whoever relays it keeps it no longer than the import takes. 409 for the owner, an owner seat or a service account; the owner rule applies.

|  |  |
|---|---|
| Who may call | browser session or API key, admins |
| MCP tool | None, HTTP only: a transfer bundle is a binary stream |
| Errors | 400, 401, 403, 404, 409, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `user_id` | path | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |

**Reply 200**: The bundle: a gzip'd tar of manifest.json, files/<file id> and parts/<part>.jsonl

Raw bytes, as `application/x-transfer+gzip`.

### POST /api/admin/users/{user_id}/import

Import an account's data from another instance

The body is a bundle from POST /api/admin/users/{user_id}/export on another instance of this app, sent as it came; it is exempt from server.body_limit_bytes and capped at transfer.max_bytes, as sent and as unpacked (413 too_large). Every record arrives as a new one of user_id's, with a new id, in one step: all of it or none. Themes and shortcuts arrive only in an account with none of its own. 400 bad_bundle for a bundle that is not well formed; 409 format_unsupported, app_mismatch or unknown_part for one this app cannot read; 413 instance_quota when the files would pass the instance's storage. 409 for the owner, an owner seat or a service account; the owner rule applies. dry_run=true reads it all and writes nothing.

|  |  |
|---|---|
| Who may call | browser session or API key, admins |
| MCP tool | None, HTTP only: a transfer bundle is a binary stream |
| Errors | 400, 401, 403, 404, 409, 413, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `user_id` | path | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |
| `on_name_clash` | query | string | no |  | A record whose name the account already has: suffix (the default) imports it with " (from <exported account's name>)" added; merge puts its items into the account's record of that name where the part supports it, and is suffix elsewhere; skip leaves it out. |
| `dry_run` | query | string | no |  | true reads the whole bundle and says what would be imported, and writes nothing; false (the default) imports it. |
| `X-CSRF-Token` | header | string | no |  | From GET /api/me. Browser sessions only. |

**Request body**

Raw bytes, as `application/x-transfer+gzip`.

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `dry_run` | boolean | yes |  |  |
| `not_transferred` | array of [`UserDataNotCopied`](#userdatanotcopied) | yes |  | The kinds of record that did not move, and why: shared between people, or not transferable yet. |
| `parts` | array of [`TransferPart`](#transferpart) | yes |  | What each part imported, in the order the app registered them. |

### POST /api/admin/users/{user_id}/reissue-login

A new login link for an account

For someone who lost their device or their link: a fresh login link for their account.

|  |  |
|---|---|
| Who may call | browser session or API key, admins |
| MCP tool | [`admin_reissue_login`](mcp.md#admin_reissue_login) |
| Errors | 400, 401, 403, 404, 409, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `user_id` | path | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `expires_in_minutes` | integer or null | no | 0 to 525600 | 0 never expires. Default auth.login_token_ttl_seconds for a link that works once, auth.multi_use_login_token_ttl_seconds otherwise. |
| `max_uses` | integer or null | no | 0 to 1000 | Sign-ins the link allows: 1-1000, or 0 for unlimited. Default 1. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `expires_at` | string (date-time) or null | yes |  | null when it never expires. |
| `expires_in_seconds` | integer | yes |  | 0 when it never expires. |
| `login_path` | string | yes |  | Path of the login link. A credential: treat it like a password. |
| `max_uses` | integer | yes |  | 0 when unlimited. |
| `unlimited` | boolean | yes |  |  |

### POST /api/admin/users/{user_id}/rename

Rename someone

Change another account's display name (1-80 characters). Only the owner, or an instance admin, renames an admin. expect, when given, is the name you think it has now; if it changed meanwhile the rename is refused with the current name.

|  |  |
|---|---|
| Who may call | browser session or API key, admins |
| MCP tool | [`admin_rename_user`](mcp.md#admin_rename_user) |
| Errors | 400, 401, 403, 404, 409, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `user_id` | path | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `display_name` | string | yes | 1 to 80 characters | 1-80 characters. |
| `expect` | string or null | no |  | The name you think they have. Answers 409 if it is another. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `display_name` | string | yes |  |  |
| `ok` | boolean | yes |  |  |

### POST /api/admin/users/{user_id}/reset-two-factor

Turn off an account's two-factor

For someone who lost both their phone and their recovery codes: switches their two-factor sign-in off so a login link lets them in again. Only the owner resets an admin's; the owner's is reset from a shell.

|  |  |
|---|---|
| Who may call | browser session or API key, admins |
| MCP tool | [`admin_reset_two_factor`](mcp.md#admin_reset_two_factor) |
| Errors | 400, 401, 403, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `user_id` | path | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ok` | boolean | yes |  |  |

### POST /api/admin/users/{user_id}/revoke-access

Revoke a user's access

For an account that may be compromised: ends every session and voids its live login link and every API key it holds, at once.

|  |  |
|---|---|
| Who may call | browser session or API key, admins |
| MCP tool | [`admin_revoke_access`](mcp.md#admin_revoke_access) |
| Errors | 400, 401, 403, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `user_id` | path | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ok` | boolean | yes |  |  |
| `revoked` | [`Revoked`](#revoked) | yes |  |  |

### POST /api/admin/users/{user_id}/role

Change an account's role

Make an account an admin, an ordinary user, or a viewer, who may read but change nothing. Only the owner takes an admin's rights away; the owner is always an admin, and nobody changes their own role. Becoming an admin ends the account's sessions and live login link. Inside an instance, only the owner makes or unmakes an instance_admin, and an instance_admin may take an admin's rights away.

|  |  |
|---|---|
| Who may call | browser session or API key, admins |
| MCP tool | [`admin_set_user_role`](mcp.md#admin_set_user_role) |
| Errors | 400, 401, 403, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `user_id` | path | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `role` | string | yes | one of `instance_admin`, `admin`, `user`, `viewer` |  |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ok` | boolean | yes |  |  |
| `role` | string | yes |  |  |

### GET /api/admin/users/{user_id}/sessions

An account's signed-in devices

Where an account is signed in: every session, with when it started and was last seen. Addresses are shown to the owner and service accounts only. Nobody sees the owner's, and only the owner sees another admin's.

|  |  |
|---|---|
| Who may call | browser session or API key, admins |
| MCP tool | [`admin_list_user_sessions`](mcp.md#admin_list_user_sessions) |
| Errors | 400, 401, 403, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `user_id` | path | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |
| `limit` | query | integer | no | 1 to 1000; default `200` | Rows to return. Default 200. |
| `offset` | query | integer | no | at least 0 | Rows to skip: the next value of the previous page. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `next` | integer or null | yes |  | Offset of the next page, or null on the last one. |
| `sessions` | array of [`Session`](#session) | yes |  |  |
| `total` | integer | yes |  |  |

### POST /api/admin/users/{user_id}/sessions/{session_id}/revoke

Sign out one of an account's devices

|  |  |
|---|---|
| Who may call | browser session or API key, admins |
| MCP tool | [`admin_revoke_user_session`](mcp.md#admin_revoke_user_session) |
| Errors | 400, 401, 403, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `user_id` | path | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |
| `session_id` | path | string | yes |  | The device's id, from GET /api/account/sessions or GET /api/admin/users/{user_id}/sessions (list_my_sessions or admin_list_user_sessions over MCP). |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ok` | boolean | yes |  |  |

### POST /api/admin/users/{user_id}/theme

Give an account a theme

Put one theme (the Theme schema) on another account and make it the one it uses. It starts from the list the account sees now (its own, else the defaults, else the built-in ones), replaces the theme with the same id or adds it at the end (at most 40), and saves that as the account's own list. Only the owner does this to an admin, and nobody to the owner.

|  |  |
|---|---|
| Who may call | browser session or API key, admins |
| MCP tool | [`admin_set_user_theme`](mcp.md#admin_set_user_theme) |
| Errors | 400, 401, 403, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `user_id` | path | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `theme` | [`Theme`](#theme) | yes |  | The theme to put on the account and make its pick, in the Theme schema. One with the same id replaces it. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ok` | boolean | yes |  |  |
| `theme_id` | string | yes |  | The theme the account now uses. |

### GET /api/admin/users/{user_id}/view-links

An account's view links

The account's view links, newest first, with what each allows and whether it still opens the account. Revoked and expired ones stay listed for 30 days.

|  |  |
|---|---|
| Who may call | browser session or API key, admins |
| MCP tool | [`admin_list_view_links`](mcp.md#admin_list_view_links) |
| Errors | 400, 401, 403, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `user_id` | path | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `links` | array of [`ViewLink`](#viewlink) | yes |  | Newest first, revoked and expired ones included for 30 days. |

### POST /api/admin/users/{user_id}/view-links

Make a view link to an account

A link that shows the account to whoever opens it, read-only, with no sign-in: what the person sees, minus their sign-in settings. It lasts 7 days and any number of visits unless you say otherwise. The owner rule applies; an owner seat and a service account have none. The path is shown only now.

|  |  |
|---|---|
| Who may call | browser session or API key, admins |
| MCP tool | [`admin_create_view_link`](mcp.md#admin_create_view_link) |
| Errors | 400, 401, 403, 404, 409, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `user_id` | path | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `auto_open` | boolean | no |  | Open the view as soon as the link is visited, without the visitor pressing Open view. Needs max_uses 0 (unlimited). Default false. |
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `expires_in_minutes` | integer or null | no | 0 to 525600 | 0 never expires. Default 10080 (7 days). |
| `label` | string | no | at most 80 characters | What the link is for, shown in the list of links. At most 80 characters. |
| `max_uses` | integer or null | no | 0 to 1000 | Visits the link allows: 1-1000, or 0 (the default) for unlimited. |
| `show_banner` | boolean | no |  | Show the visitor a banner saying whose account this is, read-only, with a Stop viewing button. Default false: the view is read-only either way, with nothing saying so. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `link` | [`ViewLink`](#viewlink) | yes |  |  |
| `view_path` | string | yes |  | Path of the view link. Anyone holding it sees the account read-only: treat it like a password. Shown only now. |

### POST /api/admin/users/{user_id}/view-links/{link_id}/revoke

Stop an account's view link

The link stops working, and every view it has open ends. The owner rule applies.

|  |  |
|---|---|
| Who may call | browser session or API key, admins |
| MCP tool | [`admin_revoke_view_link`](mcp.md#admin_revoke_view_link) |
| Errors | 400, 401, 403, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `user_id` | path | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |
| `link_id` | path | string | yes | 1 to 64 characters | The link's id, from the list of the account's view links. |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ended` | integer | yes |  | Views it had open, now ended. |
| `link` | [`ViewLink`](#viewlink) | yes |  |  |

### POST /api/bulk/admin/users/cancel-login-link

Stop an account's login link working, for many at once

Runs POST /api/admin/users/{user_id}/cancel-login-link once per item: items holds each one's id and fields, shared the fields they have in common (an item's own win). Each runs as that route would, in order, and one failing does not stop the rest; the reply says how each went. At most 100 items.

|  |  |
|---|---|
| Who may call | browser session or API key, admins |
| MCP tool | [`admin_cancel_login_link_bulk`](mcp.md#admin_cancel_login_link_bulk) |
| Errors | 400, 401, 403, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `items` | array of object | yes |  | One entry per thing to change: its id, and any field that differs from shared. |
| `items[].user_id` | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |
| `shared` | object | no |  | Fields every item gets, unless the item sets its own. |

**Reply 200**: Success

[`BulkReply`](#bulkreply).

### POST /api/bulk/admin/users/delete

Delete an account, for many at once

Runs POST /api/admin/users/{user_id}/delete once per item: items holds each one's id and fields, shared the fields they have in common (an item's own win). Each runs as that route would, in order, and one failing does not stop the rest; the reply says how each went. At most 100 items.

|  |  |
|---|---|
| Who may call | browser session or API key, admins |
| MCP tool | [`admin_delete_user_bulk`](mcp.md#admin_delete_user_bulk) |
| Errors | 400, 401, 403, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `items` | array of object | yes |  | One entry per thing to change: its id, and any field that differs from shared. |
| `items[].moved` | boolean | no |  | true once the account moved to another instance and the import there answered: each kind of record then removes here what the move took along (AUTH-89). |
| `items[].user_id` | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |
| `shared` | object | no |  | Fields every item gets, unless the item sets its own. |
| `shared.moved` | boolean | no |  | true once the account moved to another instance and the import there answered: each kind of record then removes here what the move took along (AUTH-89). |

**Reply 200**: Success

[`BulkReply`](#bulkreply).

### POST /api/bulk/admin/users/disabled

Disable or enable a user, for many at once

Runs POST /api/admin/users/{user_id}/disabled once per item: items holds each one's id and fields, shared the fields they have in common (an item's own win). Each runs as that route would, in order, and one failing does not stop the rest; the reply says how each went. At most 100 items.

|  |  |
|---|---|
| Who may call | browser session or API key, admins |
| MCP tool | [`admin_set_user_disabled_bulk`](mcp.md#admin_set_user_disabled_bulk) |
| Errors | 400, 401, 403, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `items` | array of object | yes |  | One entry per thing to change: its id, and any field that differs from shared. |
| `items[].disabled` | boolean | no |  |  |
| `items[].user_id` | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |
| `shared` | object | no |  | Fields every item gets, unless the item sets its own. |
| `shared.disabled` | boolean | no |  |  |

**Reply 200**: Success

[`BulkReply`](#bulkreply).

### POST /api/bulk/admin/users/reset-two-factor

Turn off an account's two-factor, for many at once

Runs POST /api/admin/users/{user_id}/reset-two-factor once per item: items holds each one's id and fields, shared the fields they have in common (an item's own win). Each runs as that route would, in order, and one failing does not stop the rest; the reply says how each went. At most 100 items.

|  |  |
|---|---|
| Who may call | browser session or API key, admins |
| MCP tool | [`admin_reset_two_factor_bulk`](mcp.md#admin_reset_two_factor_bulk) |
| Errors | 400, 401, 403, 404, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `items` | array of object | yes |  | One entry per thing to change: its id, and any field that differs from shared. |
| `items[].user_id` | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |
| `shared` | object | no |  | Fields every item gets, unless the item sets its own. |

**Reply 200**: Success

[`BulkReply`](#bulkreply).

### POST /api/bulk/admin/users/revoke-access

Revoke a user's access, for many at once

Runs POST /api/admin/users/{user_id}/revoke-access once per item: items holds each one's id and fields, shared the fields they have in common (an item's own win). Each runs as that route would, in order, and one failing does not stop the rest; the reply says how each went. At most 100 items.

|  |  |
|---|---|
| Who may call | browser session or API key, admins |
| MCP tool | [`admin_revoke_access_bulk`](mcp.md#admin_revoke_access_bulk) |
| Errors | 400, 401, 403, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `items` | array of object | yes |  | One entry per thing to change: its id, and any field that differs from shared. |
| `items[].user_id` | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |
| `shared` | object | no |  | Fields every item gets, unless the item sets its own. |

**Reply 200**: Success

[`BulkReply`](#bulkreply).

### POST /api/bulk/admin/users/role

Change an account's role, for many at once

Runs POST /api/admin/users/{user_id}/role once per item: items holds each one's id and fields, shared the fields they have in common (an item's own win). Each runs as that route would, in order, and one failing does not stop the rest; the reply says how each went. At most 100 items.

|  |  |
|---|---|
| Who may call | browser session or API key, admins |
| MCP tool | [`admin_set_user_role_bulk`](mcp.md#admin_set_user_role_bulk) |
| Errors | 400, 401, 403, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `items` | array of object | yes |  | One entry per thing to change: its id, and any field that differs from shared. |
| `items[].role` | string | no | one of `instance_admin`, `admin`, `user`, `viewer` |  |
| `items[].user_id` | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |
| `shared` | object | no |  | Fields every item gets, unless the item sets its own. |
| `shared.role` | string | no | one of `instance_admin`, `admin`, `user`, `viewer` |  |

**Reply 200**: Success

[`BulkReply`](#bulkreply).

### POST /api/bulk/admin/users/sessions/revoke

Sign out one of an account's devices, for many at once

Runs POST /api/admin/users/{user_id}/sessions/{session_id}/revoke once per item: items holds each one's id and fields, shared the fields they have in common (an item's own win). Each runs as that route would, in order, and one failing does not stop the rest; the reply says how each went. At most 100 items.

|  |  |
|---|---|
| Who may call | browser session or API key, admins |
| MCP tool | [`admin_revoke_user_session_bulk`](mcp.md#admin_revoke_user_session_bulk) |
| Errors | 400, 401, 403, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `items` | array of object | yes |  | One entry per thing to change: its id, and any field that differs from shared. |
| `items[].session_id` | string | yes |  | The device's id, from GET /api/account/sessions or GET /api/admin/users/{user_id}/sessions (list_my_sessions or admin_list_user_sessions over MCP). |
| `items[].user_id` | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |
| `shared` | object | no |  | Fields every item gets, unless the item sets its own. |

**Reply 200**: Success

[`BulkReply`](#bulkreply).

## Invite links

| Method | Path | Summary | Who may call |
|---|---|---|---|
| GET | [`/api/admin/invite-links`](#get-apiadmininvite-links) | List invite links | browser session or API key, admins |
| POST | [`/api/admin/invite-links`](#post-apiadmininvite-links) | Create an invite link | browser session or API key, admins |
| POST | [`/api/admin/invite-links/{link_id}/delete`](#post-apiadmininvite-linkslink_iddelete) | Delete an invite link | browser session or API key, admins |
| POST | [`/api/admin/invite-links/{link_id}/limits`](#post-apiadmininvite-linkslink_idlimits) | Change an invite link's places and expiry | browser session or API key, admins |
| POST | [`/api/admin/invite-links/{link_id}/rename`](#post-apiadmininvite-linkslink_idrename) | Rename an invite link | browser session or API key, admins |
| POST | [`/api/admin/invite-links/{link_id}/restore`](#post-apiadmininvite-linkslink_idrestore) | Undo deleting an invite link | browser session or API key, admins |
| POST | [`/api/admin/invite-links/{link_id}/revoke`](#post-apiadmininvite-linkslink_idrevoke) | Switch off an invite link | browser session or API key, admins |
| POST | [`/api/admin/invite-links/{link_id}/switch-on`](#post-apiadmininvite-linkslink_idswitch-on) | Switch an invite link back on | browser session or API key, admins |
| POST | [`/api/bulk/admin/invite-links/delete`](#post-apibulkadmininvite-linksdelete) | Delete an invite link, for many at once | browser session or API key, admins |
| POST | [`/api/bulk/admin/invite-links/restore`](#post-apibulkadmininvite-linksrestore) | Undo deleting an invite link, for many at once | browser session or API key, admins |
| POST | [`/api/bulk/admin/invite-links/revoke`](#post-apibulkadmininvite-linksrevoke) | Switch off an invite link, for many at once | browser session or API key, admins |
| POST | [`/api/bulk/admin/invite-links/switch-on`](#post-apibulkadmininvite-linksswitch-on) | Switch an invite link back on, for many at once | browser session or API key, admins |
| POST | [`/api/join/claim`](#post-apijoinclaim) | Sign in as an existing account | anyone |
| POST | [`/api/join/create`](#post-apijoincreate) | Join as a new account | anyone |
| POST | [`/api/join/info`](#post-apijoininfo) | What an invite link is | anyone |
| POST | [`/api/join/match`](#post-apijoinmatch) | Accounts matching a name | anyone |

### GET /api/admin/invite-links

List invite links

Group invite links, a page at a time: label, places used and left, expiry, and whether each still works. The links themselves are never shown again after creation. next is the offset of the following page, or null on the last one.

|  |  |
|---|---|
| Who may call | browser session or API key, admins |
| MCP tool | [`admin_list_invite_links`](mcp.md#admin_list_invite_links) |
| Errors | 400, 401, 403, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `limit` | query | integer | no | 1 to 1000; default `200` | Rows to return. Default 200. |
| `offset` | query | integer | no | at least 0 | Rows to skip: the next value of the previous page. |
| `q` | query | string | no |  | Keep links whose label or maker contains this, in any case. |
| `sort` | query | string | no | one of `label`, `used`, `expires_at` | Field to sort the whole list by. Rows without it go last. |
| `dir` | query | string | no | one of `asc`, `desc` | Default asc. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `invite_links` | array of [`InviteLink`](#invitelink) | yes |  |  |
| `next` | integer or null | yes |  | Offset of the next page, or null on the last one. |
| `total` | integer | yes |  |  |

### POST /api/admin/invite-links

Create an invite link

One link for a group: each person who opens it joins as a new account with role (user, the default, or viewer), up to max_uses people, for days days.

|  |  |
|---|---|
| Who may call | browser session or API key, admins |
| MCP tool | [`admin_create_invite_link`](mcp.md#admin_create_invite_link) |
| Errors | 400, 401, 403, 404, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `days` | integer | yes | 1 to 365 |  |
| `label` | string | yes | 1 to 80 characters |  |
| `max_uses` | integer | yes | 1 to 1000 |  |
| `role` | string | no | one of `user`, `viewer`; default `user` | The role each person who joins gets: user, or viewer (reads only). |

**Reply 201**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `created_by` | integer | yes |  |  |
| `created_by_name` | string | no |  |  |
| `expires_at` | string (date-time) | yes |  |  |
| `id` | string | yes |  |  |
| `join_path` | string | yes |  | The link to hand out, shown in this response only. A credential: treat it like a password. |
| `label` | string | yes |  |  |
| `live` | boolean | yes |  |  |
| `max_uses` | integer | yes |  |  |
| `remaining` | integer | yes |  |  |
| `revoked` | boolean | yes |  |  |
| `role` | string | yes | one of `user`, `viewer` | The role each person who joins gets. |
| `used` | integer | yes |  |  |

### POST /api/admin/invite-links/{link_id}/delete

Delete an invite link

Take an invite link off the list and stop it working. The accounts it made stay.

|  |  |
|---|---|
| Who may call | browser session or API key, admins |
| MCP tool | [`admin_delete_invite_link`](mcp.md#admin_delete_invite_link) |
| Errors | 400, 401, 403, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `link_id` | path | string | yes |  | The link's id, from GET /api/admin/invite-links (admin_list_invite_links over MCP). |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ok` | boolean | yes |  |  |

### POST /api/admin/invite-links/{link_id}/limits

Change an invite link's places and expiry

Set how many people the link may take in (never fewer than have joined) and, when days is given, a new expiry counted from now. The link then counts as this key's: revoking the key switches it off.

|  |  |
|---|---|
| Who may call | browser session or API key, admins |
| MCP tool | [`admin_set_invite_link_limits`](mcp.md#admin_set_invite_link_limits) |
| Errors | 400, 401, 403, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `link_id` | path | string | yes |  | The link's id, from GET /api/admin/invite-links (admin_list_invite_links over MCP). |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `days` | integer or null | no | 1 to 365 | Counted from now. Leave out to keep the expiry. |
| `max_uses` | integer | yes | 1 to 1000 | Not fewer than have joined. |

**Reply 200**: Success

[`InviteLink`](#invitelink).

### POST /api/admin/invite-links/{link_id}/rename

Rename an invite link

Change the label people see on an invite link's join page (1-80 characters). expect, when given, is the label you think it has now.

|  |  |
|---|---|
| Who may call | browser session or API key, admins |
| MCP tool | [`admin_rename_invite_link`](mcp.md#admin_rename_invite_link) |
| Errors | 400, 401, 403, 404, 409, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `link_id` | path | string | yes |  | The link's id, from GET /api/admin/invite-links (admin_list_invite_links over MCP). |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `expect` | string or null | no |  | The label you think it has. Answers 409 if it has another. |
| `label` | string | yes | 1 to 80 characters | 1-80 characters. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `label` | string | yes |  |  |
| `ok` | boolean | yes |  |  |

### POST /api/admin/invite-links/{link_id}/restore

Undo deleting an invite link

Bring back an invite link deleted in the last few minutes, working as before. The link then counts as this key's: revoking the key switches it off.

|  |  |
|---|---|
| Who may call | browser session or API key, admins |
| MCP tool | [`admin_restore_invite_link`](mcp.md#admin_restore_invite_link) |
| Errors | 400, 401, 403, 404, 409, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `link_id` | path | string | yes |  | The link's id, from GET /api/admin/invite-links (admin_list_invite_links over MCP). |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |

**Reply 200**: Success

[`InviteLink`](#invitelink).

### POST /api/admin/invite-links/{link_id}/revoke

Switch off an invite link

Stop an invite link from letting anyone else join or sign in through it. Accounts it already made keep working. Cannot be switched back on.

|  |  |
|---|---|
| Who may call | browser session or API key, admins |
| MCP tool | [`admin_revoke_invite_link`](mcp.md#admin_revoke_invite_link) |
| Errors | 400, 401, 403, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `link_id` | path | string | yes |  | The link's id, from GET /api/admin/invite-links (admin_list_invite_links over MCP). |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ok` | boolean | yes |  |  |

### POST /api/admin/invite-links/{link_id}/switch-on

Switch an invite link back on

|  |  |
|---|---|
| Who may call | browser session or API key, admins |
| MCP tool | [`admin_switch_on_invite_link`](mcp.md#admin_switch_on_invite_link) |
| Errors | 400, 401, 403, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `link_id` | path | string | yes |  | The link's id, from GET /api/admin/invite-links (admin_list_invite_links over MCP). |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |

**Reply 200**: Success

[`InviteLink`](#invitelink).

### POST /api/bulk/admin/invite-links/delete

Delete an invite link, for many at once

Runs POST /api/admin/invite-links/{link_id}/delete once per item: items holds each one's id and fields, shared the fields they have in common (an item's own win). Each runs as that route would, in order, and one failing does not stop the rest; the reply says how each went. At most 100 items.

|  |  |
|---|---|
| Who may call | browser session or API key, admins |
| MCP tool | [`admin_delete_invite_link_bulk`](mcp.md#admin_delete_invite_link_bulk) |
| Errors | 400, 401, 403, 404, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `items` | array of object | yes |  | One entry per thing to change: its id, and any field that differs from shared. |
| `items[].link_id` | string | yes |  | The link's id, from GET /api/admin/invite-links (admin_list_invite_links over MCP). |
| `shared` | object | no |  | Fields every item gets, unless the item sets its own. |

**Reply 200**: Success

[`BulkReply`](#bulkreply).

### POST /api/bulk/admin/invite-links/restore

Undo deleting an invite link, for many at once

Runs POST /api/admin/invite-links/{link_id}/restore once per item: items holds each one's id and fields, shared the fields they have in common (an item's own win). Each runs as that route would, in order, and one failing does not stop the rest; the reply says how each went. At most 100 items.

|  |  |
|---|---|
| Who may call | browser session or API key, admins |
| MCP tool | [`admin_restore_invite_link_bulk`](mcp.md#admin_restore_invite_link_bulk) |
| Errors | 400, 401, 403, 404, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `items` | array of object | yes |  | One entry per thing to change: its id, and any field that differs from shared. |
| `items[].link_id` | string | yes |  | The link's id, from GET /api/admin/invite-links (admin_list_invite_links over MCP). |
| `shared` | object | no |  | Fields every item gets, unless the item sets its own. |

**Reply 200**: Success

[`BulkReply`](#bulkreply).

### POST /api/bulk/admin/invite-links/revoke

Switch off an invite link, for many at once

Runs POST /api/admin/invite-links/{link_id}/revoke once per item: items holds each one's id and fields, shared the fields they have in common (an item's own win). Each runs as that route would, in order, and one failing does not stop the rest; the reply says how each went. At most 100 items.

|  |  |
|---|---|
| Who may call | browser session or API key, admins |
| MCP tool | [`admin_revoke_invite_link_bulk`](mcp.md#admin_revoke_invite_link_bulk) |
| Errors | 400, 401, 403, 404, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `items` | array of object | yes |  | One entry per thing to change: its id, and any field that differs from shared. |
| `items[].link_id` | string | yes |  | The link's id, from GET /api/admin/invite-links (admin_list_invite_links over MCP). |
| `shared` | object | no |  | Fields every item gets, unless the item sets its own. |

**Reply 200**: Success

[`BulkReply`](#bulkreply).

### POST /api/bulk/admin/invite-links/switch-on

Switch an invite link back on, for many at once

Runs POST /api/admin/invite-links/{link_id}/switch-on once per item: items holds each one's id and fields, shared the fields they have in common (an item's own win). Each runs as that route would, in order, and one failing does not stop the rest; the reply says how each went. At most 100 items.

|  |  |
|---|---|
| Who may call | browser session or API key, admins |
| MCP tool | [`admin_switch_on_invite_link_bulk`](mcp.md#admin_switch_on_invite_link_bulk) |
| Errors | 400, 401, 403, 404, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `items` | array of object | yes |  | One entry per thing to change: its id, and any field that differs from shared. |
| `items[].link_id` | string | yes |  | The link's id, from GET /api/admin/invite-links (admin_list_invite_links over MCP). |
| `shared` | object | no |  | Fields every item gets, unless the item sets its own. |

**Reply 200**: Success

[`BulkReply`](#bulkreply).

### POST /api/join/claim

Sign in as an existing account

|  |  |
|---|---|
| Who may call | anyone |
| Errors | 400, 403, 404, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `credential` | string | yes |  |  |
| `display_name` | string | no |  |  |
| `pin` | string | no |  |  |
| `user_id` | integer | no |  |  |

**Reply 200**: Success

[`Joined`](#joined).

### POST /api/join/create

Join as a new account

|  |  |
|---|---|
| Who may call | anyone |
| Errors | 400, 403, 404, 409, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `credential` | string | yes |  |  |
| `display_name` | string | no |  |  |
| `pin` | string | no |  |  |
| `user_id` | integer | no |  |  |

**Reply 201**: Success

[`Joined`](#joined).

### POST /api/join/info

What an invite link is

|  |  |
|---|---|
| Who may call | anyone |
| Errors | 400, 403, 404, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `credential` | string | yes |  |  |
| `display_name` | string | no |  |  |
| `pin` | string | no |  |  |
| `user_id` | integer | no |  |  |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `label` | string | yes |  |  |
| `remaining` | integer | yes |  |  |

### POST /api/join/match

Accounts matching a name

|  |  |
|---|---|
| Who may call | anyone |
| Errors | 400, 403, 404, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `credential` | string | yes |  |  |
| `display_name` | string | no |  |  |
| `pin` | string | no |  |  |
| `user_id` | integer | no |  |  |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `can_create` | boolean | yes |  |  |
| `matches` | array of object | yes |  |  |
| `matches[].display_name` | string | yes |  |  |
| `matches[].has_pin` | boolean | yes |  |  |
| `matches[].id` | integer | yes |  |  |

## Owner

| Method | Path | Summary | Who may call |
|---|---|---|---|
| POST | [`/api/owner/ipb`](#post-apiowneripb) | Connect iPB | browser session only, the owner |
| GET | [`/api/owner/jobs`](#get-apiownerjobs) | Background jobs | browser session only, the owner |
| POST | [`/api/owner/jobs/{name}/run`](#post-apiownerjobsnamerun) | Run a job now | browser session only, the owner |
| GET | [`/api/owner/logs/days`](#get-apiownerlogsdays) | The days on record | browser session only, instance admins and the owner |
| GET | [`/api/owner/logs/days/{date}`](#get-apiownerlogsdaysdate) | One day's entries | browser session only, instance admins and the owner |
| POST | [`/api/owner/logs/days/{date}/delete`](#post-apiownerlogsdaysdatedelete) | Delete one day | browser session only, the owner |
| GET | [`/api/owner/logs/days/{date}/download`](#get-apiownerlogsdaysdatedownload) | One day's entries as a file | browser session only, instance admins and the owner |
| GET | [`/api/owner/logs/ip-names`](#get-apiownerlogsip-names) | What the owner calls addresses | browser session only, instance admins and the owner |
| POST | [`/api/owner/logs/ip-names`](#post-apiownerlogsip-names) | Name an address or a range, or rename one | browser session only, instance admins and the owner |
| POST | [`/api/owner/logs/ip-names/delete`](#post-apiownerlogsip-namesdelete) | Take a name off an address or a range | browser session only, instance admins and the owner |
| POST | [`/api/owner/logs/prune`](#post-apiownerlogsprune) | Apply the retention rules now | browser session only, the owner |
| GET | [`/api/owner/logs/stream`](#get-apiownerlogsstream) | New log entries as they happen | browser session only, instance admins and the owner |
| GET | [`/api/owner/notifications`](#get-apiownernotifications) | What every instance sends alerts with | browser session only, the owner |
| GET | [`/api/owner/place-providers`](#get-apiownerplace-providers) | The server's keys for address search | browser session only, the owner |
| POST | [`/api/owner/place-providers/{name}/key`](#post-apiownerplace-providersnamekey) | Set the server's key for an address search | browser session only, the owner |
| GET | [`/api/owner/portal`](#get-apiownerportal) | ProjectPortal's accounts | browser session only, the owner |
| POST | [`/api/owner/portal/connect`](#post-apiownerportalconnect) | Connect ProjectPortal | browser session only, the owner |
| POST | [`/api/owner/portal/disconnect`](#post-apiownerportaldisconnect) | Disconnect ProjectPortal | browser session only, the owner |
| POST | [`/api/owner/portal/owner-sign-in`](#post-apiownerportalowner-sign-in) | Let ProjectPortal sign you in | browser session only, the owner |
| POST | [`/api/owner/pushover`](#post-apiownerpushover) | Set the Pushover app token | browser session only, the owner |
| GET | [`/api/owner/settings`](#get-apiownersettings) | config.yaml, as a form | browser session only, the owner |
| POST | [`/api/owner/settings`](#post-apiownersettings) | Save settings | browser session only, the owner |
| GET | [`/api/owner/sources`](#get-apiownersources) | Where aircraft come from | browser session only, the owner |
| POST | [`/api/owner/sources/{name}/enabled`](#post-apiownersourcesnameenabled) | Switch a source on or off | browser session only, the owner |
| POST | [`/api/owner/sources/{name}/key`](#post-apiownersourcesnamekey) | Set a source's key | browser session only, the owner |
| POST | [`/api/owner/users/{user_id}/password-access`](#post-apiownerusersuser_idpassword-access) | Allow or block an account's password | browser session only, instance admins and the owner |
| POST | [`/api/portal/owner-login-link`](#post-apiportalowner-login-link) | A login link for the owner, for ProjectPortal | API key only, admins |

### POST /api/owner/ipb

Connect iPB

|  |  |
|---|---|
| Who may call | browser session only, the owner |
| Errors | 400, 403, 404, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `token` | string | no | at most 512 characters | An app token made in iPB. Left out, the saved one is kept, unless the address changes. |
| `url` | string | yes | at most 500 characters | The iPB server's address. Empty disconnects it. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ok` | boolean | yes |  |  |

### GET /api/owner/jobs

Background jobs

|  |  |
|---|---|
| Who may call | browser session only, the owner |
| Errors | 404, 429, 503 |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `jobs` | array of [`Job`](#job) | yes |  |  |

### POST /api/owner/jobs/{name}/run

Run a job now

|  |  |
|---|---|
| Who may call | browser session only, the owner |
| Errors | 400, 403, 404, 409, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `name` | path | string | yes |  | The job's name, from GET /api/owner/jobs. |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |

**Reply 202**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ok` | boolean | yes |  |  |

### GET /api/owner/logs/days

The days on record

|  |  |
|---|---|
| Who may call | browser session only, instance admins and the owner |
| Errors | 400, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `q` | query | string | no |  | The Logs screen's search. |

**Reply 200**: Success

[`LogDays`](#logdays).

### GET /api/owner/logs/days/{date}

One day's entries

|  |  |
|---|---|
| Who may call | browser session only, instance admins and the owner |
| Errors | 400, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `date` | path | string | yes |  | The day's date, from GET /api/owner/logs/days. |
| `q` | query | string | no |  | The Logs screen's search. |
| `before` | query | integer or null | no | at least 0 |  |
| `limit` | query | integer | no | 1 to 1000; default `200` | Rows to return. Default 200. |

**Reply 200**: Success

[`LogDay`](#logday).

### POST /api/owner/logs/days/{date}/delete

Delete one day

|  |  |
|---|---|
| Who may call | browser session only, the owner |
| Errors | 400, 403, 404, 409, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `date` | path | string | yes |  | The day's date, from GET /api/owner/logs/days. |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `deleted` | boolean | yes |  |  |

### GET /api/owner/logs/days/{date}/download

One day's entries as a file

|  |  |
|---|---|
| Who may call | browser session only, instance admins and the owner |
| Errors | 400, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `date` | path | string | yes |  | The day's date, from GET /api/owner/logs/days. |

**Reply 200**: Success

Text, as `application/x-ndjson`.

### GET /api/owner/logs/ip-names

What the owner calls addresses

|  |  |
|---|---|
| Who may call | browser session only, instance admins and the owner |
| Errors | 403, 404, 429, 503 |

**Reply 200**: Success

[`IPNames`](#ipnames).

### POST /api/owner/logs/ip-names

Name an address or a range, or rename one

|  |  |
|---|---|
| Who may call | browser session only, instance admins and the owner |
| Errors | 400, 403, 404, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `name` | string | yes | 1 to 80 characters |  |
| `target` | string | yes | e.g. `10.0.0.0/24` | An address, or a range such as 10.0.0.0/24. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `name` | string | yes |  |  |
| `target` | string | yes |  |  |

### POST /api/owner/logs/ip-names/delete

Take a name off an address or a range

|  |  |
|---|---|
| Who may call | browser session only, instance admins and the owner |
| Errors | 400, 403, 404, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `target` | string | yes | e.g. `10.0.0.0/24` | An address, or a range such as 10.0.0.0/24. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `deleted` | boolean | yes |  |  |

### POST /api/owner/logs/prune

Apply the retention rules now

|  |  |
|---|---|
| Who may call | browser session only, the owner |
| Errors | 400, 403, 404, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |

**Reply 200**: Success

[`PruneResult`](#pruneresult).

### GET /api/owner/logs/stream

New log entries as they happen

|  |  |
|---|---|
| Who may call | browser session only, instance admins and the owner |
| Errors | 400, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `q` | query | string | no |  | The Logs screen's search. |

**Reply 200**: Success

Text, as `text/event-stream`.

### GET /api/owner/notifications

What every instance sends alerts with

|  |  |
|---|---|
| Who may call | browser session only, the owner |
| Errors | 404, 429, 503 |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ipb_token_set` | boolean | yes |  |  |
| `ipb_url` | string | yes |  | Empty when no iPB server is connected. |
| `pushover_on` | boolean | yes |  | False when flyover.pushover_url is empty, which switches Pushover off. |
| `pushover_token_set` | boolean | yes |  |  |

### GET /api/owner/place-providers

The server's keys for address search

|  |  |
|---|---|
| Who may call | browser session only, the owner |
| Errors | 404, 429, 503 |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `providers` | array of [`PlaceProvider`](#placeprovider) | yes |  |  |

### POST /api/owner/place-providers/{name}/key

Set the server's key for an address search

|  |  |
|---|---|
| Who may call | browser session only, the owner |
| Errors | 400, 403, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `name` | path | string | yes |  | The provider's name, as the list of providers gives it. |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `key` | string | yes | at most 512 characters | Stored encrypted and never shown again. Empty removes it. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ok` | boolean | yes |  |  |

### GET /api/owner/portal

ProjectPortal's accounts

The service accounts ProjectPortal works through, each with its live keys and when they expire.

|  |  |
|---|---|
| Who may call | browser session only, the owner |
| Errors | 404, 429, 503 |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `accounts` | array of [`PortalAccount`](#portalaccount) | yes |  | Every service account, oldest first. |

### POST /api/owner/portal/connect

Connect ProjectPortal

Makes the service account named name (ProjectPortal when left out) if there is none, and one admin key for it, lasting days (1-365), that may make keys for other accounts and never makes sign-in links for other admins. owner_sign_in true also lets it sign you, the owner, in. Answers with the key and its credential, shown only now: paste it into ProjectPortal as this app's admin key.

|  |  |
|---|---|
| Who may call | browser session only, the owner |
| Errors | 400, 403, 404, 409, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `days` | integer | yes | 1 to 365 | How long the key lasts, in days. |
| `name` | string | no | 1 to 80 characters; default `ProjectPortal` | The service account's name. Left out: ProjectPortal. |
| `owner_sign_in` | boolean or null | no |  | true lets the account sign you, the owner, in (owner_sign_in); false stops it. Left out: unchanged. |

**Reply 201**: Success

[`NewAPIKey`](#newapikey).

### POST /api/owner/portal/disconnect

Disconnect ProjectPortal

Revokes every key of the service account user_id, and with them every key and link those keys made. The account stays, with no way in, until Connect gives it a key again.

|  |  |
|---|---|
| Who may call | browser session only, the owner |
| Errors | 400, 403, 404, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `user_id` | integer | yes |  | The service account. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ok` | boolean | yes |  |  |
| `revoked` | integer | yes |  | Its keys revoked. The keys and links they made went with them. |

### POST /api/owner/portal/owner-sign-in

Let ProjectPortal sign you in

on true lets the service account user_id make one-time, 15-minute login links for you, the owner, so Join and Open in ProjectPortal sign you in as yourself. on false stops it. Links it already made still work until used or expired; Disconnect voids them.

|  |  |
|---|---|
| Who may call | browser session only, the owner |
| Errors | 400, 403, 404, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `on` | boolean | yes |  | true lets it make one-time login links for you; false stops it. |
| `user_id` | integer | yes | at least 1 | The service account. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ok` | boolean | yes |  |  |

### POST /api/owner/pushover

Set the Pushover app token

|  |  |
|---|---|
| Who may call | browser session only, the owner |
| Errors | 400, 403, 404, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `token` | string | yes | at most 200 characters | An app token from pushover.net/apps/build. Stored encrypted and never shown again. Empty removes it. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ok` | boolean | yes |  |  |

### GET /api/owner/settings

config.yaml, as a form

|  |  |
|---|---|
| Who may call | browser session only, the owner |
| Errors | 404, 429, 503 |

**Reply 200**: Success

[`SettingsSnapshot`](#settingssnapshot).

### POST /api/owner/settings

Save settings

|  |  |
|---|---|
| Who may call | browser session only, the owner |
| Errors | 400, 403, 404, 409, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `changes` | object | yes |  | Setting paths and their new values. |
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `version` | string | yes |  |  |

**Reply 200**: Success

[`SettingsResult`](#settingsresult).

### GET /api/owner/sources

Where aircraft come from

|  |  |
|---|---|
| Who may call | browser session only, the owner |
| Errors | 404, 429, 503 |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `sources` | array of [`AircraftSource`](#aircraftsource) | yes |  |  |

### POST /api/owner/sources/{name}/enabled

Switch a source on or off

|  |  |
|---|---|
| Who may call | browser session only, the owner |
| Errors | 400, 403, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `name` | path | string | yes |  | The source's name, as the list of sources gives it. |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `enabled` | boolean | yes |  |  |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ok` | boolean | yes |  |  |

### POST /api/owner/sources/{name}/key

Set a source's key

|  |  |
|---|---|
| Who may call | browser session only, the owner |
| Errors | 400, 403, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `name` | path | string | yes |  | The source's name, as the list of sources gives it. |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `key` | string | yes | at most 512 characters | Stored encrypted and never shown again. Empty removes it. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ok` | boolean | yes |  |  |

### POST /api/owner/users/{user_id}/password-access

Allow or block an account's password

|  |  |
|---|---|
| Who may call | browser session only, instance admins and the owner |
| Errors | 400, 403, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `user_id` | path | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `allowed` | boolean | yes |  |  |
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ok` | boolean | yes |  |  |
| `password_blocked` | boolean | yes |  |  |

### POST /api/portal/owner-login-link

A login link for the owner, for ProjectPortal

Only a service account's key, and only once the owner switched on "Sign me in from ProjectPortal" for that account (403 otherwise). Answers a login link for the owner that works once, for 15 minutes, and user_id, the owner's id here. Two-factor sign-in still asks for a code.

|  |  |
|---|---|
| Who may call | API key only, admins |
| MCP tool | None, HTTP only: ProjectPortal's own call: a way in as the owner is never an agent's tool. |
| Errors | 400, 401, 403, 404, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `expires_at` | string (date-time) or null | yes |  | null when it never expires. |
| `expires_in_seconds` | integer | yes |  | 0 when it never expires. |
| `login_path` | string | yes |  | Path of the login link. A credential: treat it like a password. |
| `max_uses` | integer | yes |  | 0 when unlimited. |
| `unlimited` | boolean | yes |  |  |
| `user_id` | integer | yes |  | The owner's account id here. |

## Webhooks

| Method | Path | Summary | Who may call |
|---|---|---|---|
| GET | [`/api/owner/webhooks`](#get-apiownerwebhooks) | Webhooks | browser session only, the owner |
| POST | [`/api/owner/webhooks`](#post-apiownerwebhooks) | Create a webhook | browser session only, the owner |
| GET | [`/api/owner/webhooks/events`](#get-apiownerwebhooksevents) | Events a webhook can ask for | browser session only, the owner |
| POST | [`/api/owner/webhooks/{webhook_id}/delete`](#post-apiownerwebhookswebhook_iddelete) | Delete a webhook | browser session only, the owner |
| GET | [`/api/owner/webhooks/{webhook_id}/deliveries`](#get-apiownerwebhookswebhook_iddeliveries) | Recent deliveries | browser session only, the owner |
| POST | [`/api/owner/webhooks/{webhook_id}/deliveries/{delivery_id}/resend`](#post-apiownerwebhookswebhook_iddeliveriesdelivery_idresend) | Send a failed delivery again | browser session only, the owner |
| POST | [`/api/owner/webhooks/{webhook_id}/enabled`](#post-apiownerwebhookswebhook_idenabled) | Switch a webhook on or off | browser session only, the owner |
| POST | [`/api/owner/webhooks/{webhook_id}/rename`](#post-apiownerwebhookswebhook_idrename) | Rename a webhook | browser session only, the owner |
| POST | [`/api/owner/webhooks/{webhook_id}/restore`](#post-apiownerwebhookswebhook_idrestore) | Undo deleting a webhook | browser session only, the owner |
| POST | [`/api/owner/webhooks/{webhook_id}/rotate-secret`](#post-apiownerwebhookswebhook_idrotate-secret) | Replace a webhook's signing secret | browser session only, the owner |
| POST | [`/api/owner/webhooks/{webhook_id}/target`](#post-apiownerwebhookswebhook_idtarget) | Change a webhook's address and events | browser session only, the owner |
| POST | [`/api/owner/webhooks/{webhook_id}/test`](#post-apiownerwebhookswebhook_idtest) | Send a test event | browser session only, the owner |

### GET /api/owner/webhooks

Webhooks

|  |  |
|---|---|
| Who may call | browser session only, the owner |
| Errors | 400, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `limit` | query | integer | no | 1 to 1000; default `200` | Rows to return. Default 200. |
| `offset` | query | integer | no | at least 0 | Rows to skip: the next value of the previous page. |
| `q` | query | string | no |  | Keep webhooks whose name or address contains this, in any case. |
| `sort` | query | string | no | one of `name`, `url`, `enabled` | Field to sort the whole list by. Rows without it go last. |
| `dir` | query | string | no | one of `asc`, `desc` | Default asc. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `next` | integer or null | yes |  | Offset of the next page, or null on the last one. |
| `total` | integer | yes |  |  |
| `webhooks` | array of [`Webhook`](#webhook) | yes |  |  |

### POST /api/owner/webhooks

Create a webhook

|  |  |
|---|---|
| Who may call | browser session only, the owner |
| Errors | 400, 403, 404, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `events` | array of string | yes |  |  |
| `name` | string | yes | 1 to 80 characters |  |
| `url` | string | yes | 1 to 2000 characters |  |

**Reply 201**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `created_at` | string (date-time) | yes |  |  |
| `enabled` | boolean | yes |  |  |
| `events` | array of string | yes |  |  |
| `id` | string | yes |  |  |
| `name` | string | yes |  |  |
| `secret` | string | yes |  | Shown in this response only. |
| `url` | string | yes |  |  |

### GET /api/owner/webhooks/events

Events a webhook can ask for

|  |  |
|---|---|
| Who may call | browser session only, the owner |
| Errors | 404, 429, 503 |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `events` | array of string | yes |  |  |

### POST /api/owner/webhooks/{webhook_id}/delete

Delete a webhook

|  |  |
|---|---|
| Who may call | browser session only, the owner |
| Errors | 400, 403, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `webhook_id` | path | string | yes |  | The webhook's id, from GET /api/owner/webhooks. |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ok` | boolean | yes |  |  |

### GET /api/owner/webhooks/{webhook_id}/deliveries

Recent deliveries

|  |  |
|---|---|
| Who may call | browser session only, the owner |
| Errors | 400, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `webhook_id` | path | string | yes |  | The webhook's id, from GET /api/owner/webhooks. |
| `limit` | query | integer | no | 1 to 1000; default `200` | Rows to return. Default 200. |
| `offset` | query | integer | no | at least 0 | Rows to skip: the next value of the previous page. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `deliveries` | array of [`WebhookDelivery`](#webhookdelivery) | yes |  |  |
| `next` | integer or null | yes |  | Offset of the next page, or null on the last one. |
| `total` | integer | yes |  |  |

### POST /api/owner/webhooks/{webhook_id}/deliveries/{delivery_id}/resend

Send a failed delivery again

A new delivery with the same body. The failed one stays listed.

|  |  |
|---|---|
| Who may call | browser session only, the owner |
| Errors | 400, 401, 403, 404, 409, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `webhook_id` | path | string | yes |  | The webhook's id, from GET /api/owner/webhooks. |
| `delivery_id` | path | string | yes |  | The delivery's id, from GET /api/owner/webhooks/{webhook_id}/deliveries. |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |

**Reply 202**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ok` | boolean | yes |  |  |

### POST /api/owner/webhooks/{webhook_id}/enabled

Switch a webhook on or off

|  |  |
|---|---|
| Who may call | browser session only, the owner |
| Errors | 400, 403, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `webhook_id` | path | string | yes |  | The webhook's id, from GET /api/owner/webhooks. |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `enabled` | boolean | yes |  |  |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ok` | boolean | yes |  |  |

### POST /api/owner/webhooks/{webhook_id}/rename

Rename a webhook

|  |  |
|---|---|
| Who may call | browser session only, the owner |
| Errors | 400, 403, 404, 409, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `webhook_id` | path | string | yes |  | The webhook's id, from GET /api/owner/webhooks. |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `expect` | string or null | no |  | The name you think it has. Answers 409 if it has another. |
| `name` | string | yes | 1 to 80 characters | 1-80 characters. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `name` | string | yes |  |  |
| `ok` | boolean | yes |  |  |

### POST /api/owner/webhooks/{webhook_id}/restore

Undo deleting a webhook

|  |  |
|---|---|
| Who may call | browser session only, the owner |
| Errors | 400, 403, 404, 409, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `webhook_id` | path | string | yes |  | The webhook's id, from GET /api/owner/webhooks. |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |

**Reply 200**: Success

[`Webhook`](#webhook).

### POST /api/owner/webhooks/{webhook_id}/rotate-secret

Replace a webhook's signing secret

|  |  |
|---|---|
| Who may call | browser session only, the owner |
| Errors | 400, 403, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `webhook_id` | path | string | yes |  | The webhook's id, from GET /api/owner/webhooks. |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `secret` | string | yes |  | Shown only here. The old one has stopped working. |

### POST /api/owner/webhooks/{webhook_id}/target

Change a webhook's address and events

|  |  |
|---|---|
| Who may call | browser session only, the owner |
| Errors | 400, 403, 404, 409, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `webhook_id` | path | string | yes |  | The webhook's id, from GET /api/owner/webhooks. |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `events` | array of string | yes |  |  |
| `expect` | object or null | no |  | What you think it has now. Answers 409 if it has something else. |
| `expect.events` | array of string | yes |  |  |
| `expect.url` | string | yes |  |  |
| `url` | string | yes | 1 to 2000 characters | Checked like a new webhook's. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ok` | boolean | yes |  |  |

### POST /api/owner/webhooks/{webhook_id}/test

Send a test event

|  |  |
|---|---|
| Who may call | browser session only, the owner |
| Errors | 400, 403, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `webhook_id` | path | string | yes |  | The webhook's id, from GET /api/owner/webhooks. |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |

**Reply 202**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ok` | boolean | yes |  |  |

## Monitoring

| Method | Path | Summary | Who may call |
|---|---|---|---|
| GET | [`/api/api.json`](#get-apiapijson) | This document | browser session or API key, anyone signed in |
| GET | [`/api/api.md`](#get-apiapimd) | The API reference as Markdown tables for people | browser session or API key, anyone signed in |
| GET | [`/api/health`](#get-apihealth) | Is the process up | anyone |
| GET | [`/api/mcp.json`](#get-apimcpjson) | The MCP tools: every tool /mcp has, its arguments, and the route it stands for | browser session or API key, anyone signed in |
| GET | [`/api/mcp.md`](#get-apimcpmd) | The MCP tools as Markdown tables for people | browser session or API key, anyone signed in |
| GET | [`/api/ready`](#get-apiready) | Can the server do real work | anyone |
| GET | [`/mcp`](#get-mcp) | Refused: this server has no stream | anyone |
| POST | [`/mcp`](#post-mcp) | Model Context Protocol, at the key's role | API key only, anyone signed in |
| DELETE | [`/mcp`](#delete-mcp) | Refused: this server keeps no sessions | anyone |
| GET | [`/metrics`](#get-metrics) | Prometheus metrics | API key only, admins |

### GET /api/api.json

This document

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | None, HTTP only: The API reference itself; GET /api/mcp.json is the MCP one. |
| Errors | 401, 404, 429, 503 |

**Reply 200**: Success

An empty object.

### GET /api/api.md

The API reference as Markdown tables for people

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | None, HTTP only: The API reference itself, for people; GET /api/api.json is the same as JSON. |
| Errors | 401, 404, 429, 503 |

**Reply 200**: Success

Text, as `text/markdown`.

### GET /api/health

Is the process up

|  |  |
|---|---|
| Who may call | anyone |
| Errors | 429, 503 |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ok` | boolean | yes |  |  |

### GET /api/mcp.json

The MCP tools: every tool /mcp has, its arguments, and the route it stands for

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | None, HTTP only: The MCP reference itself; tools/list gives the same list. |
| Errors | 401, 404, 429, 503 |

**Reply 200**: Success

An empty object.

### GET /api/mcp.md

The MCP tools as Markdown tables for people

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | None, HTTP only: The MCP reference itself, for people; tools/list gives the same list. |
| Errors | 401, 404, 429, 503 |

**Reply 200**: Success

Text, as `text/markdown`.

### GET /api/ready

Can the server do real work

|  |  |
|---|---|
| Who may call | anyone |
| Errors | 429, 503 |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ok` | boolean | yes |  |  |

### GET /mcp

Refused: this server has no stream

|  |  |
|---|---|
| Who may call | anyone |
| Errors | 404, 429, 503 |

**Reply 405**: Success

### POST /mcp

Model Context Protocol, at the key's role

|  |  |
|---|---|
| Who may call | API key only, anyone signed in |
| MCP tool | None, HTTP only: The MCP endpoint itself. |
| Errors | 400, 401, 403, 404, 429, 503 |

**Request body**

An empty object.

**Reply 200**: Success

An empty object.

### DELETE /mcp

Refused: this server keeps no sessions

|  |  |
|---|---|
| Who may call | anyone |
| Errors | 404, 429, 503 |

**Reply 405**: Success

### GET /metrics

Prometheus metrics

|  |  |
|---|---|
| Who may call | API key only, admins |
| MCP tool | None, HTTP only: Scraped by Prometheus over HTTP. |
| Errors | 401, 403, 404, 429, 503 |

**Reply 200**: Success

Text, as `text/plain`.

## Flyovers

| Method | Path | Summary | Who may call |
|---|---|---|---|
| GET | [`/api/admin/place-providers`](#get-apiadminplace-providers) | The instance's keys for address search | browser session or API key, admins |
| POST | [`/api/admin/place-providers/{name}/key`](#post-apiadminplace-providersnamekey) | Set the instance's key for an address search | browser session or API key, admins |
| GET | [`/api/aircraft`](#get-apiaircraft) | Aircraft on the map, or around you and your zones | browser session or API key, anyone signed in |
| GET | [`/api/aircraft/{hex}/flight`](#get-apiaircrafthexflight) | Where an aircraft is flying from and to, and where it has been | browser session or API key, anyone signed in |
| GET | [`/api/airports`](#get-apiairports) | Find an airport | browser session or API key, anyone signed in |
| GET | [`/api/alerts`](#get-apialerts) | Your past alerts | browser session or API key, anyone signed in |
| GET | [`/api/alerts/flying`](#get-apialertsflying) | Which past alerts' aircraft are still in the air | browser session or API key, anyone signed in |
| GET | [`/api/alerts/{id}/live`](#get-apialertsidlive) | Follow a past alert's aircraft | browser session or API key, anyone signed in |
| GET | [`/api/alerts/{id}/replay`](#get-apialertsidreplay) | The flight behind a past alert | browser session or API key, anyone signed in |
| POST | [`/api/elevation`](#post-apielevation) | Look up the ground's height | browser session or API key, anyone signed in |
| POST | [`/api/location`](#post-apilocation) | Say where you are | browser session or API key, anyone signed in |
| POST | [`/api/location/forget`](#post-apilocationforget) | Stop following you | browser session or API key, anyone signed in |
| GET | [`/api/map-tiles/google/attribution`](#get-apimap-tilesgoogleattribution) | Whose data Google's map shows | browser session only, anyone signed in |
| GET | [`/api/map-tiles/google/{zoom}/{x}/{y}`](#get-apimap-tilesgooglezoomxy) | A piece of Google's map | browser session only, anyone signed in |
| GET | [`/api/overhead`](#get-apioverhead) | What is over your zones now, and what is about to be | browser session or API key, anyone signed in |
| GET | [`/api/passes`](#get-apipasses) | What has flown over your zones | browser session or API key, anyone signed in |
| GET | [`/api/places/history`](#get-apiplaceshistory) | Your past searches | browser session or API key, anyone signed in |
| POST | [`/api/places/history/clear`](#post-apiplaceshistoryclear) | Forget your past searches | browser session or API key, anyone signed in |
| POST | [`/api/places/provider`](#post-apiplacesprovider) | Choose who finds places for you | browser session or API key, anyone signed in |
| GET | [`/api/places/providers`](#get-apiplacesproviders) | Who finds places for you | browser session or API key, anyone signed in |
| POST | [`/api/places/providers/{name}/key`](#post-apiplacesprovidersnamekey) | Set your own key for an address search | browser session or API key, anyone signed in |
| POST | [`/api/places/resolve`](#post-apiplacesresolve) | Pick a suggested place | browser session or API key, anyone signed in |
| POST | [`/api/places/search`](#post-apiplacessearch) | Find a place by name | browser session or API key, anyone signed in |
| POST | [`/api/places/suggest`](#post-apiplacessuggest) | Suggest places while someone types | browser session or API key, anyone signed in |
| GET | [`/api/plane-alerts`](#get-apiplane-alerts) | List your plane alerts | browser session or API key, anyone signed in |
| POST | [`/api/plane-alerts`](#post-apiplane-alerts) | Create a plane alert | browser session or API key, anyone signed in |
| POST | [`/api/plane-alerts/{plane_alert_id}`](#post-apiplane-alertsplane_alert_id) | Change a plane alert | browser session or API key, anyone signed in |
| POST | [`/api/plane-alerts/{plane_alert_id}/delete`](#post-apiplane-alertsplane_alert_iddelete) | Delete a plane alert | browser session or API key, anyone signed in |
| POST | [`/api/plane-alerts/{plane_alert_id}/restore`](#post-apiplane-alertsplane_alert_idrestore) | Put a deleted plane alert back | browser session or API key, anyone signed in |
| GET | [`/api/zones`](#get-apizones) | List your zones | browser session or API key, anyone signed in |
| POST | [`/api/zones`](#post-apizones) | Create a zone | browser session or API key, anyone signed in |
| GET | [`/api/zones/hearable`](#get-apizoneshearable) | Where an aircraft counts as hearable from your zones | browser session or API key, anyone signed in |
| POST | [`/api/zones/hearable/preview`](#post-apizoneshearablepreview) | Where an aircraft would count as hearable from a zone that is not saved | browser session or API key, anyone signed in |
| POST | [`/api/zones/{zone_id}`](#post-apizoneszone_id) | Change a zone | browser session or API key, anyone signed in |
| GET | [`/api/zones/{zone_id}/analysis`](#get-apizoneszone_idanalysis) | What usually flies near one of your zones | browser session or API key, anyone signed in |
| POST | [`/api/zones/{zone_id}/delete`](#post-apizoneszone_iddelete) | Delete a zone | browser session or API key, anyone signed in |
| POST | [`/api/zones/{zone_id}/leave`](#post-apizoneszone_idleave) | Say that you have left a zone | browser session or API key, anyone signed in |
| POST | [`/api/zones/{zone_id}/restore`](#post-apizoneszone_idrestore) | Put a deleted zone back | browser session or API key, anyone signed in |
| POST | [`/api/zones/{zone_id}/switch`](#post-apizoneszone_idswitch) | Turn a zone on or off for a while | browser session or API key, anyone signed in |
| POST | [`/api/zones/{zone_id}/watch`](#post-apizoneszone_idwatch) | Watch a zone for a while | browser session or API key, anyone signed in |

### GET /api/admin/place-providers

The instance's keys for address search

The address searches that take a key, and whether this instance has one for everyone in it. A key itself is never shown.

|  |  |
|---|---|
| Who may call | browser session or API key, admins |
| MCP tool | [`admin_place_providers_list`](mcp.md#admin_place_providers_list) |
| Errors | 401, 403, 404, 429, 503 |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `providers` | array of [`PlaceProvider`](#placeprovider) | yes |  |  |

### POST /api/admin/place-providers/{name}/key

Set the instance's key for an address search

Used for everyone in this instance who has no key of their own, in place of the server's. It is stored encrypted and never shown again. An empty key removes it.

|  |  |
|---|---|
| Who may call | browser session or API key, admins |
| MCP tool | [`admin_place_providers_set_key`](mcp.md#admin_place_providers_set_key) |
| Errors | 400, 401, 403, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `name` | path | string | yes |  | The provider's name, as the list of providers gives it. |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `key` | string | yes | at most 512 characters | Stored encrypted and never shown again. Empty removes it. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ok` | boolean | yes |  |  |

### GET /api/aircraft

Aircraft on the map, or around you and your zones

With south, west, north and east: every aircraft in that box, wherever it is, and any other that is on its way to one of your zones. Without: every aircraft near enough to reach one of your switched-on zones, or within 40 nautical miles of where you last said you are, nearest first. Each has its expected path, where that crosses your zones, and the zones it is predicted to pass. Only positions from your sources are used: see GET /api/sources.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`aircraft_list`](mcp.md#aircraft_list) |
| Errors | 400, 401, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `south` | query | number or null | no | -90 to 90 | With west, north and east: the part of the map to show, instead of what is around you and your zones. Positions there are then looked for, for 20 seconds after you last asked. |
| `west` | query | number or null | no | -180 to 180 | More than east when the box crosses the 180th meridian. |
| `north` | query | number or null | no | -90 to 90 |  |
| `east` | query | number or null | no | -180 to 180 |  |
| `view` | query | string | no | at most 32 characters | Any word, to tell apart several boxes you are watching at once: up to 3. |
| `map_id` | query | string | no | at most 64 characters | One of your maps, from GET /api/saved-maps (saved_maps_list over MCP): plane_alert_ids then says which aircraft its plane alerts pick out. Its zones do not change the answer. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `aircraft` | array of [`Aircraft`](#aircraft) | yes |  |  |
| `complete` | boolean | yes |  | False when the box is too large to show everything in it: aircraft far from its middle, or the paths, are left out. |
| `credits` | array of [`DataCredit`](#datacredit) | yes |  | Where these positions came from. Show this wherever you show them. |
| `looking` | boolean | yes |  | True until a source has answered about the whole box for the first time. Ask again in a second or two. |
| `working` | boolean | yes |  | False when no source has answered for a minute: aircraft may be missing. |

### GET /api/aircraft/{hex}/flight

Where an aircraft is flying from and to, and where it has been

The airports it goes between, when it took off, about when it will land and the path it has flown, as far as they can be found. Anything not known is null.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`aircraft_flight`](mcp.md#aircraft_flight) |
| Errors | 400, 401, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `hex` | path | string | yes | at most 16 characters | The aircraft's hex, from GET /api/aircraft (aircraft_list over MCP). |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `departed_at` | string (date-time) or null | yes |  | When it took off, or null when not known. |
| `departed_estimated` | boolean | yes |  | True when departed_at is worked out from the distance flown, because the takeoff was not seen. |
| `destination` | [`Airport`](#airport) or null | yes |  | Where it is expected to land, or null when not known: by the published route, else the airport it is coming in to land at. Either airport can be known without the other. |
| `first_heard_at` | string (date-time) or null | yes |  | When it was first heard on this flight, already in the air. Null when its origin or takeoff is known, or when nothing is. |
| `first_heard_near` | [`Airport`](#airport) or null | yes |  | The larger airport nearest to where that was, to say roughly where: it need not have left from there. |
| `hex` | string | yes |  |  |
| `lands_at` | string (date-time) or null | yes |  | When it should land, estimated from the distance left and its speed. Not the airline's schedule. Null when not known. |
| `origin` | [`Airport`](#airport) or null | yes |  | Where it left from, or null when not known: by the published route of an airline flight, unless the aircraft is plainly not flying it, else the airport it was seen to take off from. |
| `trail` | array of object | yes |  | Where it has been on this flight, oldest first, as the corners of a line that ends at the aircraft. Empty on the ground or when not known, and it may start after the takeoff. |
| `trail[].lat` | number | yes |  |  |
| `trail[].lon` | number | yes |  |  |

### GET /api/airports

Find an airport

The airports a code, name or city could mean, the best match first, to make an alert about one. Up to 8. Helipads are left out.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`airports_search`](mcp.md#airports_search) |
| Errors | 400, 401, 409, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `q` | query | string | no | 2 to 100 characters | A code, or part of a name or city. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `airports` | array of [`AlertAirport`](#alertairport) | yes |  |  |

### GET /api/alerts

Your past alerts

Every aircraft you were alerted about, as it was predicted at that moment, newest first. Kept for flyover.history_days.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`alerts_list`](mcp.md#alerts_list) |
| Errors | 400, 401, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `limit` | query | integer | no | 1 to 1000; default `200` | Rows to return. Default 200. |
| `offset` | query | integer | no | at least 0 | Rows to skip: the next value of the previous page. |
| `q` | query | string | no |  | Keep alerts whose aircraft, type, zone or plane alert contains this, in any case. |
| `sort` | query | string | no | one of `created_at`, `name`, `zone_name`, `altitude_ft`, `distance_m` | Field to sort the whole list by. Newest first without it. |
| `dir` | query | string | no | one of `asc`, `desc` | Default asc. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `alerts` | array of [`FlyoverAlert`](#flyoveralert) | yes |  |  |
| `next` | integer or null | yes |  | Offset of the next page, or null on the last one. |
| `total` | integer | yes |  |  |

### GET /api/alerts/flying

Which past alerts' aircraft are still in the air

Looks at the aircraft of your alerts from the last 12 hours, the newest 50 of them. Follow one with GET /api/alerts/{id}/live (alert_live over MCP). One that is not listed may still be flying where no receiver hears it.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`alerts_flying`](mcp.md#alerts_flying) |
| Errors | 401, 429, 503 |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ids` | array of string | yes |  | The alerts whose aircraft is in the air now, on the same flight. |

### GET /api/alerts/{id}/live

Follow a past alert's aircraft

Where the aircraft of one of your alerts is now, if it is still on that flight, wherever that is. Ask every 5 seconds or so to follow it: for 20 seconds after each question it is looked for where it is, not only around your zones. Only for alerts from the last 12 hours.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`alert_live`](mcp.md#alert_live) |
| Errors | 400, 401, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `id` | path | string | yes | at most 64 characters | The alert's id, from GET /api/alerts (alerts_list over MCP). |
| `since` | query | string | no | at most 40 characters | Leave out positions up to this moment, as RFC 3339: the at of the last one you have. Without it, those since the alert. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `aircraft` | [`LiveAircraft`](#liveaircraft) or null | yes |  | Where it is now. Null unless flying. |
| `flown` | array of [`ReplayFix`](#replayfix) | yes |  | Where it has been since, oldest first, up to now. A stretch nobody heard is missing. |
| `hearable` | array of [`HearableArea`](#hearablearea) | yes |  | As in GET /api/alerts/{id}/replay, for the reach_m of these positions. |
| `path` | array of object | yes |  | Where it is expected to go in the next 4 minutes. |
| `path[].lat` | number | yes |  |  |
| `path[].lon` | number | yes |  |  |
| `state` | string | yes | one of `flying`, `landed`, `lost`, `searching` | landed: it is on the ground, or on another flight since. lost: no receiver hears it now. searching: it could not be looked for just now, so ask again in a few seconds. |

### GET /api/alerts/{id}/replay

The flight behind a past alert

Where the aircraft was predicted to go when you were alerted, where it really went, how near it came, and what your zone counted as hearable. Alerts from before flights were recorded have an estimated line at most.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`alert_replay`](mcp.md#alert_replay) |
| Errors | 400, 401, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `id` | path | string | yes | at most 64 characters | The alert's id, from GET /api/alerts (alerts_list over MCP). |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `flown` | array of [`ReplayFix`](#replayfix) | yes |  | Where it went, from up to 5 minutes before the alert, for as long as it was heard, to 1 hour after the expected pass. Less often from 2 minutes after the pass on. |
| `hearable` | array of [`HearableArea`](#hearablearea) | yes |  | Where the aircraft counts as hearable from the zone, once for each reach_m among the positions. It is wider the lower it flies. |
| `kind` | string | yes | one of `recorded`, `estimated`, `none` | recorded: flown and predicted hold the flight. estimated: the alert is from before flights were recorded, and line is a straight line worked out from what was kept. none: too little was kept for that. |
| `line` | array of object | yes |  | The estimated line, in the direction it flew. Empty unless kind is estimated. |
| `line[].lat` | number | yes |  |  |
| `line[].lon` | number | yes |  |  |
| `live` | boolean | yes |  | True while it is still being recorded. GET /api/alerts/{id}/live (alert_live over MCP) has where it is now. |
| `nearest` | [`ReplayNearest`](#replaynearest) or null | yes |  | Where it really came nearest to the zone. Null when not known, or not reached in what was recorded. |
| `pass_reach_m` | number or null | yes |  | The reach_m at the height it was expected to pass at. |
| `predicted` | array of [`ReplayFix`](#replayfix) | yes |  | Where it was expected to go when the alert was sent. |
| `rule` | [`ReplayRule`](#replayrule) or null | yes |  | What the zone counted as a pass. Null when that was not kept and the zone is gone. |
| `zone` | [`ReplayZone`](#replayzone) or null | yes |  | The zone as it was then, or for an alert that was not recorded as it is now. Null for a zone that follows you, whose place is never kept, and for one that is gone. |

### POST /api/elevation

Look up the ground's height

Feet above sea level, for a zone's elevation_ft. Asks the service in flyover.elevation_url, for a point rounded to about 1 km.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`elevation_lookup`](mcp.md#elevation_lookup) |
| Errors | 400, 401, 403, 404, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `lat` | number | yes |  |  |
| `lon` | number | yes |  |  |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `elevation_ft` | number | yes |  |  |

### POST /api/location

Say where you are

Moves your follow zones here for the next 10 minutes. Only each device's latest position is kept, in memory. Zones whose alert_when is there switch on when it shows you there, and off when it shows you have left. Send it again as you move: the web page does while it is open, and a phone's own automation can with an API key.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`location_set`](mcp.md#location_set) |
| Errors | 400, 401, 403, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `accuracy_m` | number or null | no | 0 to 100000000 | How far off the position may be, in meters, if known. One that may be more than 200 m off never says that you got to a zone or left it. |
| `altitude_m` | number or null | no | -500 to 10000 | Your height above sea level in meters, if known. |
| `check_only` | boolean | no |  | Only see whether you got to a zone or left one, for zones whose alert_when is there. The position is not kept, and your follow zones stay where they are. |
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `device_id` | string | no | at most 64 characters | Which of your devices this is: any id it keeps for itself. Zones with the same device_id go around it, and nothing else moves them. |
| `lat` | number | yes |  |  |
| `lon` | number | yes |  |  |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `arrived` | boolean | yes |  | Whether it only just got there, by this position. |
| `ok` | boolean | yes |  |  |
| `zone_id` | string | yes |  | The zone this device is at, of those whose alert_when is there. Empty for none. |
| `zone_name` | string | yes |  |  |

### POST /api/location/forget

Stop following you

Forgets where your devices are, or one of them. The follow zones around them wait until you send another position.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`location_forget`](mcp.md#location_forget) |
| Errors | 400, 401, 403, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `device_id` | string | no | at most 64 characters | Forget only this device's position. Left out, all of them. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ok` | boolean | yes |  |  |

### GET /api/map-tiles/google/attribution

Whose data Google's map shows

The text Google wants beside its map for the part in view.

|  |  |
|---|---|
| Who may call | browser session only, anyone signed in |
| Errors | 400, 401, 403, 404, 409, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `zoom` | query | integer | no | 0 to 22 |  |
| `south` | query | number | no | -90 to 90 |  |
| `north` | query | number | no | -90 to 90 |  |
| `west` | query | number | no | -180 to 180 |  |
| `east` | query | number | no | -180 to 180 |  |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `copyright` | string | yes |  |  |

### GET /api/map-tiles/google/{zoom}/{x}/{y}

A piece of Google's map

For someone who searches with Google. Fetched from Google with the key in use and not kept here.

|  |  |
|---|---|
| Who may call | browser session only, anyone signed in |
| Errors | 400, 401, 403, 404, 409, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `zoom` | path | integer | yes | 0 to 22 |  |
| `x` | path | integer | yes | at least 0 |  |
| `y` | path | integer | yes | at least 0 |  |

**Reply 200**: The picture

Text, as `image/png`.

### GET /api/overhead

What is over your zones now, and what is about to be

For each zone: the aircraft over it or heard there now, and those on their way, each with how near, how high and how loud. Ask about one zone by its name. What has already gone over is in GET /api/passes (passes_list over MCP), and where an aircraft is flying from and to in GET /api/aircraft/{hex}/flight (aircraft_flight over MCP).

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`overhead`](mcp.md#overhead) |
| Errors | 400, 401, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `zone` | query | string | no | at most 80 characters | A zone's name, part of one, or its id, in any case. All the zones that match are answered about. Without it, every zone that is switched on. |
| `within_m` | query | number or null | no | 0 to 16100 | Also list in now any aircraft this near the zone's edge, in meters, heard or not. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `at` | string (date-time) | yes |  |  |
| `credits` | array of [`DataCredit`](#datacredit) | yes |  | Where these positions came from. Show this wherever you show them. |
| `zones` | array of [`OverheadZone`](#overheadzone) | yes |  |  |

### GET /api/passes

What has flown over your zones

Every aircraft that went over a zone or was probably heard there, newest first, whether or not you were alerted. One shows up as soon as it is past its nearest point. Ask about one zone by its name. A zone that goes where you go has only the aircraft it alerted about. What is there now is in GET /api/overhead (overhead over MCP).

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`passes_list`](mcp.md#passes_list) |
| Errors | 400, 401, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `limit` | query | integer | no | 1 to 1000; default `200` | Rows to return. Default 200. |
| `offset` | query | integer | no | at least 0 | Rows to skip: the next value of the previous page. |
| `zone` | query | string | no | at most 80 characters | A zone's name, part of one, or its id, in any case. Without it, every zone that is switched on. |
| `minutes` | query | integer | no | 0 to 525600 | How far back to look, 60 without it. Nothing is kept longer than flyover.traffic_days. |
| `within_m` | query | number or null | no | 0 to 16100 | Also list any aircraft that came this near the zone's edge, in meters, heard or not. |
| `military` | query | boolean | no |  | Only military aircraft. |
| `q` | query | string | no |  | Keep passes whose aircraft, type, kind or registration contains this, in any case. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `next` | integer or null | yes |  | Offset of the next page, or null on the last one. |
| `passes` | array of [`PastPass`](#pastpass) | yes |  |  |
| `total` | integer | yes |  |  |
| `zones` | array of [`ZoneWatch`](#zonewatch) | yes |  | The zones looked at, and how well each is watched now. |

### GET /api/places/history

Your past searches

What you searched the map for with the service you use now, and what was found. Nobody else can see them, not even through a view link.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`places_history`](mcp.md#places_history) |
| Errors | 401, 429, 503 |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `searches` | array of [`PastSearch`](#pastsearch) | yes |  | The last used first, at most 200. |

### POST /api/places/history/clear

Forget your past searches

All of them, with every service. They cannot be put back.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`places_history_clear`](mcp.md#places_history_clear) |
| Errors | 400, 401, 403, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ok` | boolean | yes |  |  |

### POST /api/places/provider

Choose who finds places for you

Your map's search asks this service from now on. With google your map is Google's too, because its results may not be shown on another. One that needs a key is refused until there is one you can use.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`places_set_provider`](mcp.md#places_set_provider) |
| Errors | 400, 401, 403, 404, 409, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `name` | string | yes | at most 40 characters | The provider's name, from GET /api/places/providers. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ok` | boolean | yes |  |  |

### GET /api/places/providers

Who finds places for you

Every service that can find an address for the map's search, which one you chose, and whose key it uses: yours, else your instance's, else the server's. A key itself is never shown.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`places_providers`](mcp.md#places_providers) |
| Errors | 401, 404, 429, 503 |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `providers` | array of [`PlaceProvider`](#placeprovider) | yes |  |  |

### POST /api/places/providers/{name}/key

Set your own key for an address search

Your searches use it instead of a shared one. It is stored encrypted and never shown again. An empty key removes it.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`places_set_key`](mcp.md#places_set_key) |
| Errors | 400, 401, 403, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `name` | path | string | yes |  | The provider's name, as the list of providers gives it. |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `key` | string | yes | at most 512 characters | Stored encrypted and never shown again. Empty removes it. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ok` | boolean | yes |  |  |

### POST /api/places/resolve

Pick a suggested place

Answers where a suggestion is, and remembers it with your past searches. query is what was typed. Send the suggestion's id, or the suggestion as place when it had none.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`places_resolve`](mcp.md#places_resolve) |
| Errors | 400, 401, 403, 404, 409, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `id` | string | no | at most 400 characters | The suggestion's id, when it had one. |
| `near` | object or null | no |  | Where to prefer places around, such as the middle of the map. It is rounded to about 10 km before a service is told, and Google is not told. |
| `near.lat` | number | yes |  |  |
| `near.lon` | number | yes |  |  |
| `place` | [`Place`](#place) or null | no |  | The suggestion itself, when it said where it is. |
| `query` | string | yes | 1 to 200 characters | A country, city, address or landmark. |

**Reply 200**: Success

[`Place`](#place).

### POST /api/places/search

Find a place by name

Where a country, city or address is, for a zone. Asks the service you chose (GET /api/places/providers), unless you searched for the same before, around the same place: then its answer from that time is given.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`places_search`](mcp.md#places_search) |
| Errors | 400, 401, 403, 404, 409, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `near` | object or null | no |  | Where to prefer places around, such as the middle of the map. It is rounded to about 10 km before a service is told, and Google is not told. |
| `near.lat` | number | yes |  |  |
| `near.lon` | number | yes |  |  |
| `query` | string | yes | 1 to 200 characters | A country, city, address or landmark. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `past` | boolean | yes |  | You searched for this before, and nobody was asked again. |
| `places` | array of [`Place`](#place) | yes |  | Up to 5, best match first. |

### POST /api/places/suggest

Suggest places while someone types

Like a search, for a query that is not finished. Empty when the service you chose does not allow that, as Nominatim does not. Nothing is remembered until one is picked (POST /api/places/resolve).

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`places_suggest`](mcp.md#places_suggest) |
| Errors | 400, 401, 403, 404, 409, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `near` | object or null | no |  | Where to prefer places around, such as the middle of the map. It is rounded to about 10 km before a service is told, and Google is not told. |
| `near.lat` | number | yes |  |  |
| `near.lon` | number | yes |  |  |
| `query` | string | yes | 1 to 200 characters | A country, city, address or landmark. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `places` | array of [`PlaceSuggestion`](#placesuggestion) | yes |  | Up to 5, best match first. |

### GET /api/plane-alerts

List your plane alerts

The aircraft you chose to hear about, by callsign, type, class or registration, and how many of them are near enough now. Nobody else can see them.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`plane_alerts_list`](mcp.md#plane_alerts_list) |
| Errors | 400, 401, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `limit` | query | integer | no | 1 to 1000; default `200` | Rows to return. Default 200. |
| `offset` | query | integer | no | at least 0 | Rows to skip: the next value of the previous page. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `class_groups` | array of object | yes |  | The same classes, in groups to choose from. |
| `class_groups[].classes` | array of string | yes |  |  |
| `class_groups[].name` | string | yes |  |  |
| `classes` | array of string | yes |  | Every class an alert can be for. |
| `max` | integer | yes |  | The most one person may have. |
| `next` | integer or null | yes |  | Offset of the next page, or null on the last one. |
| `plane_alerts` | array of [`PlaneAlert`](#planealert) | yes |  |  |
| `total` | integer | yes |  |  |

### POST /api/plane-alerts

Create a plane alert

You are alerted when an aircraft that matches comes within the distance of your zones, whether or not it can be heard there or is heading there. Once for each aircraft, and again only after it was away for 15 minutes. Those already there when you create it are not alerted about. Give at least one of callsigns, types, classes, registrations and military_only, or an airport_id with events: landings and takeoffs there, what comes near it, and airline flights on their way to it.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`plane_alerts_create`](mcp.md#plane_alerts_create) |
| Errors | 400, 401, 403, 404, 409, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `airport_id` | string | no | at most 16 characters | To be told about an airport in place of your zones: its id, from GET /api/airports (airports_search over MCP). No field has to say which aircraft then: with none, every one counts. |
| `callsigns` | array of string | no |  | Such as JIA5420, or JIA* for an airline. * is any characters and ? any one, in any case. Here, in types and in registrations, any one entry is enough, and every field that has any must match. |
| `classes` | array of string | no |  | Classes of aircraft, such as helicopter or tanker: classes in GET /api/plane-alerts has them all, and icon in GET /api/aircraft is an aircraft's. |
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `distance_m` | number | yes | 0 to 402337 | How near it has to come to the edge of the zone, or for near to the airport, in meters: 1609 to 402336 (250 miles). Large distances ask the sources about more sky. |
| `enabled` | boolean | yes |  |  |
| `events` | array of string | no |  | With airport_id, what to tell about, at least one: landing (coming in to land there), takeoff (just took off from there), near (within distance_m of it), inbound (an airline flight whose published route ends there). |
| `ipb` | boolean | yes |  | Send through iPB. |
| `military_only` | boolean | no |  | Only military aircraft. On its own, every one of them. |
| `name` | string | no | at most 80 characters | Left out, it is named after what it matches. |
| `push` | boolean | yes |  | Send to your own devices. |
| `pushover` | boolean | yes |  | Send through Pushover. |
| `quiet_from` | string | no |  | HH:MM. Alerts from here to quiet_to are kept in the history and not sent. |
| `quiet_to` | string | no |  | HH:MM, which may be the next morning. |
| `registrations` | array of string | no |  | Registrations, such as N123AB or N*PD, or aircraft addresses (hex). |
| `sound` | string | no | at most 64 characters | What Pushover plays, as for a zone. |
| `time_zone` | string | no |  | The time zone of the quiet hours, such as America/New_York. |
| `types` | array of string | no |  | ICAO aircraft types, such as C17, B74* or CRJ?. |
| `urgency` | string | no | one of `quiet`, `normal`, `high`, `emergency` | As for a zone. high when left out. |
| `zone_id` | string | no |  | The zone it has to come near, from GET /api/zones (zones_list over MCP). Left out, any that is switched on. |

**Reply 201**: Success

[`PlaneAlert`](#planealert).

### POST /api/plane-alerts/{plane_alert_id}

Change a plane alert

Replaces every setting, so send them all.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`plane_alerts_update`](mcp.md#plane_alerts_update) |
| Errors | 400, 401, 403, 404, 409, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `plane_alert_id` | path | string | yes |  | The plane alert's id, from GET /api/plane-alerts (plane_alerts_list over MCP). |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `airport_id` | string | no | at most 16 characters | To be told about an airport in place of your zones: its id, from GET /api/airports (airports_search over MCP). No field has to say which aircraft then: with none, every one counts. |
| `callsigns` | array of string | no |  | Such as JIA5420, or JIA* for an airline. * is any characters and ? any one, in any case. Here, in types and in registrations, any one entry is enough, and every field that has any must match. |
| `classes` | array of string | no |  | Classes of aircraft, such as helicopter or tanker: classes in GET /api/plane-alerts has them all, and icon in GET /api/aircraft is an aircraft's. |
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `distance_m` | number | yes | 0 to 402337 | How near it has to come to the edge of the zone, or for near to the airport, in meters: 1609 to 402336 (250 miles). Large distances ask the sources about more sky. |
| `enabled` | boolean | yes |  |  |
| `events` | array of string | no |  | With airport_id, what to tell about, at least one: landing (coming in to land there), takeoff (just took off from there), near (within distance_m of it), inbound (an airline flight whose published route ends there). |
| `ipb` | boolean | yes |  | Send through iPB. |
| `military_only` | boolean | no |  | Only military aircraft. On its own, every one of them. |
| `name` | string | no | at most 80 characters | Left out, it is named after what it matches. |
| `push` | boolean | yes |  | Send to your own devices. |
| `pushover` | boolean | yes |  | Send through Pushover. |
| `quiet_from` | string | no |  | HH:MM. Alerts from here to quiet_to are kept in the history and not sent. |
| `quiet_to` | string | no |  | HH:MM, which may be the next morning. |
| `registrations` | array of string | no |  | Registrations, such as N123AB or N*PD, or aircraft addresses (hex). |
| `sound` | string | no | at most 64 characters | What Pushover plays, as for a zone. |
| `time_zone` | string | no |  | The time zone of the quiet hours, such as America/New_York. |
| `types` | array of string | no |  | ICAO aircraft types, such as C17, B74* or CRJ?. |
| `urgency` | string | no | one of `quiet`, `normal`, `high`, `emergency` | As for a zone. high when left out. |
| `zone_id` | string | no |  | The zone it has to come near, from GET /api/zones (zones_list over MCP). Left out, any that is switched on. |

**Reply 200**: Success

[`PlaneAlert`](#planealert).

### POST /api/plane-alerts/{plane_alert_id}/delete

Delete a plane alert

It can be put back for 10 minutes.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`plane_alerts_delete`](mcp.md#plane_alerts_delete) |
| Errors | 400, 401, 403, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `plane_alert_id` | path | string | yes |  | The plane alert's id, from GET /api/plane-alerts (plane_alerts_list over MCP). |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ok` | boolean | yes |  |  |

### POST /api/plane-alerts/{plane_alert_id}/restore

Put a deleted plane alert back

Undoes a delete from the last 10 minutes.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`plane_alerts_restore`](mcp.md#plane_alerts_restore) |
| Errors | 400, 401, 403, 404, 409, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `plane_alert_id` | path | string | yes |  | The plane alert's id, from GET /api/plane-alerts (plane_alerts_list over MCP). |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ok` | boolean | yes |  |  |

### GET /api/zones

List your zones

The places you watch, by name, and where you last said you were. Nobody else can see them.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`zones_list`](mcp.md#zones_list) |
| Errors | 400, 401, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `limit` | query | integer | no | 1 to 1000; default `200` | Rows to return. Default 200. |
| `offset` | query | integer | no | at least 0 | Rows to skip: the next value of the previous page. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `class_groups` | array of object | yes |  | The same classes, in groups to choose from. |
| `class_groups[].classes` | array of string | yes |  |  |
| `class_groups[].name` | string | yes |  |  |
| `classes` | array of string | yes |  | Every class of aircraft a zone's filter can be for. |
| `elevation_lookup` | boolean | yes |  |  |
| `max` | integer | yes |  | The most zones one person may have. |
| `next` | integer or null | yes |  | Offset of the next page, or null on the last one. |
| `place_provider` | string | yes |  | The service that finds places for you, empty when searching is off. With google, what it finds may only be shown on Google's map. |
| `place_search` | boolean | yes |  | Whether POST /api/places/search is switched on. |
| `place_suggest` | boolean | yes |  | Whether that service suggests places while you type. |
| `position` | [`LivePosition`](#liveposition) or null | yes |  | Where you last said you were, or null once that is over 10 minutes old. |
| `total` | integer | yes |  |  |
| `zones` | array of [`Zone`](#zone) | yes |  |  |

### POST /api/zones

Create a zone

Watch a place: you are alerted before an aircraft passes over it, or close enough to hear.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`zones_create`](mcp.md#zones_create) |
| Errors | 400, 401, 403, 409, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `alert_when` | string or null | no | one of `any`, `times`, `started`, `there` | When it alerts. any: any time, which a new one that leaves it out does. times: only for aircraft that reach it in one of windows. started: only while a watch from POST /api/zones/{zone_id}/watch (zones_watch over MCP) is running. there: only while you are there, going by POST /api/location; not for follow zones. Left out of a change, this, windows, watch_minutes and the there_ fields stay as they were. Changing it ends a running watch. |
| `center` | object or null | no |  | The middle of a circle. |
| `center.lat` | number | yes |  |  |
| `center.lon` | number | yes |  |  |
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `device_id` | string or null | no | at most 64 characters | For follow: go around this one device, by the device_id it sends to POST /api/location. Empty goes around whichever device said last where it is. Left out of a change, it stays as it was. |
| `device_name` | string | no | at most 80 characters | What to call that device. Only read with device_id. |
| `elevation_ft` | number | no | -1500 to 30000 | The ground's height above sea level, in feet. POST /api/elevation looks it up. |
| `enabled` | boolean | yes |  | Changing it is for good: it ends a switch from POST /api/zones/{zone_id}/switch (zones_switch over MCP). |
| `filter` | object or null | no |  | Alert only about aircraft that match any one entry of any field here, such as military true with classes helicopter for both. It narrows what mode counts: a hearing zone still has to hear them, so use hearing or overhead, not military, to add others to military ones. Every aircraft when a new one leaves it out, or when it is empty ({}). skip_medical is apart from those: it leaves out aircraft that match too. Left out of a change, it stays as it was, and one that is sent replaces all of it. |
| `filter.callsigns` | array of string | no |  | Such as JIA5420, or JIA* for an airline. |
| `filter.classes` | array of string | no |  | Classes of aircraft, such as helicopter or tanker: classes in GET /api/zones (zones_list over MCP) has them all, and icon in GET /api/aircraft is an aircraft's. military_helicopter and tandem_helicopter are classes of their own. |
| `filter.military` | boolean | no |  | Every military aircraft. |
| `filter.registrations` | array of string | no |  | Registrations, such as N123AB or N*PD, or aircraft addresses (hex). |
| `filter.skip_hidden_owner` | boolean | no |  | With skip_medical, also leave out civilian helicopters registered to a trust, a bank or a leasing company, assuming that they are medical. Some are not. Does nothing without skip_medical. |
| `filter.skip_medical` | boolean | no |  | Leave out air ambulances and hospital aircraft, also ones that match an entry. They are known by their registered owner or callsign, so one registered to a trust, a bank or a leasing company can still alert: see skip_hidden_owner. |
| `filter.types` | array of string | no |  | ICAO aircraft types, such as C17, B74* or CRJ?. * is any characters and ? any one, in any case, here and in the two below. |
| `heard_above_db` | number or null | no | 20 to 90 | For hearing and military: the least estimated level at the zone's edge that counts, in dB. Lower counts more aircraft; 48 is normal. Left out, sensitivity decides. With neither, a new zone gets 48 and a change leaves it as it was. |
| `ignore_height` | boolean or null | no |  | For hearing and military: judge how loud an aircraft is only by how far to the side it passes, as if it flew low. Everything that crosses the zone then counts, and much that passes near it. max_altitude_ft still applies. false when a new one leaves it out; left out of a change, it stays as it was. |
| `ipb` | boolean | yes |  | Send through iPB. |
| `lead_minutes` | number | yes | 0.5 to 20 | How many minutes' warning to aim for. Parts of a minute are fine. The longer it is, the less certain the pass. |
| `max_altitude_ft` | number | no | 0 to 100000 | Leave out aircraft passing higher than this, in feet above sea level. 0 is no limit. |
| `military_overhead` | boolean or null | no |  | For hearing and military: a military aircraft whose path crosses the zone counts however high or quiet it is. max_altitude_ft still applies. true when a new one leaves it out; left out of a change, it stays as it was. |
| `mode` | string | yes | one of `hearing`, `overhead`, `military` | hearing: probably loud enough to hear from the zone. overhead: the path crosses the zone. military: like hearing, for military aircraft only. |
| `name` | string | yes | 1 to 80 characters |  |
| `points` | array of object | no |  | A polygon's 3-100 corners in order, the first not repeated. |
| `points[].lat` | number | yes |  |  |
| `points[].lon` | number | yes |  |  |
| `push` | boolean | yes |  | Send to your own devices. |
| `pushover` | boolean or null | no |  | Send through Pushover. Left out of a change, it stays as it was. |
| `quiet_from` | string | no |  | HH:MM. Alerts from here to quiet_to are kept in the history and not sent. |
| `quiet_to` | string | no |  | HH:MM, which may be the next morning. |
| `radius_m` | number | no | 0 to 80000 | Meters, 50 to 80000. How large the place is, not how far to look: aircraft are looked for as far out as the warning time needs. |
| `sensitivity` | integer or null | no | 1 to 5 | A round number in place of heard_above_db, which wins when both are sent: 1 only what is loud (60 dB), 3 normal (48 dB), 5 anything that might be made out (36 dB). |
| `shape` | string | yes | one of `circle`, `polygon`, `follow` | circle needs center and radius_m, polygon needs points, follow needs radius_m and goes where POST /api/location says you are. |
| `sound` | string or null | no | at most 64 characters | What Pushover plays: an id from GET /api/notifications/pushover/sounds (notifications_pushover_sounds over MCP), or empty for your usual one. A quiet alert plays nothing. Left out of a change, it stays as it was. |
| `steady_anyway_seconds` | integer or null | no | 0 to 300 | For steady_only: count an aircraft that is still turning once it looks to be this many seconds away or less. 0, which a new one that leaves it out gets, is never; left out of a change, it stays as it was. |
| `steady_only` | boolean or null | no |  | Wait for an aircraft that is turning to straighten toward the zone, unless it is so close that it passes however the turn ends. true when a new one leaves it out; left out of a change, it stays as it was. |
| `steady_turn_seconds` | integer or null | no | 5 to 180 | For steady_only: it has to pass whether its turn ends now or goes on for up to this many seconds. Lower alerts earlier and is wrong more often. 90 when a new one leaves it out; left out of a change, it stays as it was. |
| `there_distance_m` | number or null | no | 10 to 5000 | For arrive: how near the middle, in meters. 61 (200 feet) when left out. |
| `there_keep_gps` | boolean | no |  | true leaves your follow zones on while you are there too. Otherwise they pause, those of the device that got there and those of any device. |
| `there_on` | string or null | no | one of `enter`, `arrive` | For there, when you count as there. enter, the usual: as soon as you cross into the zone. arrive: once you have stayed near its middle. Either way you have left once you are at least 50 m outside. Only read with alert_when, like the three below. |
| `there_seconds` | integer or null | no | 0 to 600 | For arrive: how long to stay near it. 10 when left out. |
| `time_zone` | string | no |  | The time zone of the quiet hours and windows, such as America/New_York. |
| `urgency` | string or null | no | one of `quiet`, `normal`, `high`, `emergency` | How hard Pushover and iPB try to be noticed. quiet makes no sound, high gets through Pushover's quiet hours, emergency repeats until you acknowledge it or the aircraft has passed. high when a new one leaves it out; left out of a change, it stays as it was. |
| `watch_minutes` | integer | no | 0 to 1440 | How long the page's Go button watches the zone for. 60 when left out. It starts nothing itself. |
| `windows` | array of object | no |  | The times for times, 1 to 10. They need time_zone. |
| `windows[].days` | array of integer | yes |  | The days it starts on: 0 is Sunday, 6 Saturday. |
| `windows[].from` | string | yes |  | HH:MM. |
| `windows[].to` | string | yes |  | HH:MM. When it is not after from, it is the next day's. |

**Reply 201**: Success

[`Zone`](#zone).

### GET /api/zones/hearable

Where an aircraft counts as hearable from your zones

The outline around each of your zones inside which that kind of aircraft, at that height, is estimated to be loud enough to count. The lower it flies, the wider it is.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`zones_hearable`](mcp.md#zones_hearable) |
| Errors | 400, 401, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `kind` | query | string | no | one of `fighter`, `military_heavy`, `heavy`, `airliner`, `regional`, `business_jet`, `turboprop`, `helicopter`, `piston`, `quiet` | What the aircraft sounds like: kind in GET /api/aircraft (aircraft_list over MCP). |
| `altitude_ft` | query | number | no | -1500 to 100000 | Its height above sea level. |
| `civilian` | query | boolean | no |  | True for an aircraft that is not military: zones that only count military ones are then left out. |
| `hex` | query | string | no | at most 16 characters | The aircraft's hex, for a real one: zones whose filter leaves it out are then left out. |
| `typical` | query | boolean | no |  | True for an example and not a real aircraft: a zone with a lower height limit is then measured at that limit, not left out. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `areas` | array of [`ZoneHearableArea`](#zonehearablearea) | yes |  | One for each switched-on zone that could hear it. Zones for only directly overhead, and those it is too high for, are left out. |

### POST /api/zones/hearable/preview

Where an aircraft would count as hearable from a zone that is not saved

Like GET /api/zones/hearable, for settings that are still being chosen. Nothing is saved.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`zones_hearable_preview`](mcp.md#zones_hearable_preview) |
| Errors | 400, 401, 403, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `kind` | query | string | no | one of `fighter`, `military_heavy`, `heavy`, `airliner`, `regional`, `business_jet`, `turboprop`, `helicopter`, `piston`, `quiet` | What the aircraft sounds like: kind in GET /api/aircraft (aircraft_list over MCP). |
| `altitude_ft` | query | number | no | -1500 to 100000 | Its height above sea level. |
| `civilian` | query | boolean | no |  | True for an aircraft that is not military: zones that only count military ones are then left out. |
| `hex` | query | string | no | at most 16 characters | The aircraft's hex, for a real one: zones whose filter leaves it out are then left out. |
| `typical` | query | boolean | no |  | True for an example and not a real aircraft: a zone with a lower height limit is then measured at that limit, not left out. |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `center` | object | no |  | The middle of a circle. |
| `center.lat` | number | yes |  |  |
| `center.lon` | number | yes |  |  |
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `device_id` | string | no | at most 64 characters | For follow: the device it goes around, empty for whichever said last where it is. |
| `elevation_ft` | number | no | -1500 to 30000 |  |
| `filter` | object | no |  | As for POST /api/zones. |
| `filter.callsigns` | array of string | no |  | Such as JIA5420, or JIA* for an airline. |
| `filter.classes` | array of string | no |  | Classes of aircraft, such as helicopter or tanker: classes in GET /api/zones (zones_list over MCP) has them all, and icon in GET /api/aircraft is an aircraft's. military_helicopter and tandem_helicopter are classes of their own. |
| `filter.military` | boolean | no |  | Every military aircraft. |
| `filter.registrations` | array of string | no |  | Registrations, such as N123AB or N*PD, or aircraft addresses (hex). |
| `filter.skip_hidden_owner` | boolean | no |  | With skip_medical, also leave out civilian helicopters registered to a trust, a bank or a leasing company, assuming that they are medical. Some are not. Does nothing without skip_medical. |
| `filter.skip_medical` | boolean | no |  | Leave out air ambulances and hospital aircraft, also ones that match an entry. They are known by their registered owner or callsign, so one registered to a trust, a bank or a leasing company can still alert: see skip_hidden_owner. |
| `filter.types` | array of string | no |  | ICAO aircraft types, such as C17, B74* or CRJ?. * is any characters and ? any one, in any case, here and in the two below. |
| `heard_above_db` | number or null | no | 20 to 90 | As for POST /api/zones. |
| `ignore_height` | boolean | no |  | As for POST /api/zones. |
| `max_altitude_ft` | number | no | 0 to 100000 | Above sea level. 0 is no limit. |
| `mode` | string | yes | one of `hearing`, `overhead`, `military` |  |
| `points` | array of object | no |  |  |
| `points[].lat` | number | yes |  |  |
| `points[].lon` | number | yes |  |  |
| `radius_m` | number | no | 0 to 80000 |  |
| `sensitivity` | integer or null | no | 1 to 5 | As for POST /api/zones. |
| `shape` | string | yes | one of `circle`, `polygon`, `follow` | As for POST /api/zones. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `area` | [`HearableArea`](#hearablearea) or null | yes |  | Null when it does not count as hearable from there, or the place is not known. |

### POST /api/zones/{zone_id}

Change a zone

Replaces every setting of the zone, so send them all. Left out, the hearing level, steady_only and the two numbers that go with it, military_overhead, ignore_height, filter, pushover, urgency, sound, alert_when and device_id stay as they were.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`zones_update`](mcp.md#zones_update) |
| Errors | 400, 401, 403, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `zone_id` | path | string | yes |  | The zone's id, from GET /api/zones (zones_list over MCP). |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `alert_when` | string or null | no | one of `any`, `times`, `started`, `there` | When it alerts. any: any time, which a new one that leaves it out does. times: only for aircraft that reach it in one of windows. started: only while a watch from POST /api/zones/{zone_id}/watch (zones_watch over MCP) is running. there: only while you are there, going by POST /api/location; not for follow zones. Left out of a change, this, windows, watch_minutes and the there_ fields stay as they were. Changing it ends a running watch. |
| `center` | object or null | no |  | The middle of a circle. |
| `center.lat` | number | yes |  |  |
| `center.lon` | number | yes |  |  |
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `device_id` | string or null | no | at most 64 characters | For follow: go around this one device, by the device_id it sends to POST /api/location. Empty goes around whichever device said last where it is. Left out of a change, it stays as it was. |
| `device_name` | string | no | at most 80 characters | What to call that device. Only read with device_id. |
| `elevation_ft` | number | no | -1500 to 30000 | The ground's height above sea level, in feet. POST /api/elevation looks it up. |
| `enabled` | boolean | yes |  | Changing it is for good: it ends a switch from POST /api/zones/{zone_id}/switch (zones_switch over MCP). |
| `filter` | object or null | no |  | Alert only about aircraft that match any one entry of any field here, such as military true with classes helicopter for both. It narrows what mode counts: a hearing zone still has to hear them, so use hearing or overhead, not military, to add others to military ones. Every aircraft when a new one leaves it out, or when it is empty ({}). skip_medical is apart from those: it leaves out aircraft that match too. Left out of a change, it stays as it was, and one that is sent replaces all of it. |
| `filter.callsigns` | array of string | no |  | Such as JIA5420, or JIA* for an airline. |
| `filter.classes` | array of string | no |  | Classes of aircraft, such as helicopter or tanker: classes in GET /api/zones (zones_list over MCP) has them all, and icon in GET /api/aircraft is an aircraft's. military_helicopter and tandem_helicopter are classes of their own. |
| `filter.military` | boolean | no |  | Every military aircraft. |
| `filter.registrations` | array of string | no |  | Registrations, such as N123AB or N*PD, or aircraft addresses (hex). |
| `filter.skip_hidden_owner` | boolean | no |  | With skip_medical, also leave out civilian helicopters registered to a trust, a bank or a leasing company, assuming that they are medical. Some are not. Does nothing without skip_medical. |
| `filter.skip_medical` | boolean | no |  | Leave out air ambulances and hospital aircraft, also ones that match an entry. They are known by their registered owner or callsign, so one registered to a trust, a bank or a leasing company can still alert: see skip_hidden_owner. |
| `filter.types` | array of string | no |  | ICAO aircraft types, such as C17, B74* or CRJ?. * is any characters and ? any one, in any case, here and in the two below. |
| `heard_above_db` | number or null | no | 20 to 90 | For hearing and military: the least estimated level at the zone's edge that counts, in dB. Lower counts more aircraft; 48 is normal. Left out, sensitivity decides. With neither, a new zone gets 48 and a change leaves it as it was. |
| `ignore_height` | boolean or null | no |  | For hearing and military: judge how loud an aircraft is only by how far to the side it passes, as if it flew low. Everything that crosses the zone then counts, and much that passes near it. max_altitude_ft still applies. false when a new one leaves it out; left out of a change, it stays as it was. |
| `ipb` | boolean | yes |  | Send through iPB. |
| `lead_minutes` | number | yes | 0.5 to 20 | How many minutes' warning to aim for. Parts of a minute are fine. The longer it is, the less certain the pass. |
| `max_altitude_ft` | number | no | 0 to 100000 | Leave out aircraft passing higher than this, in feet above sea level. 0 is no limit. |
| `military_overhead` | boolean or null | no |  | For hearing and military: a military aircraft whose path crosses the zone counts however high or quiet it is. max_altitude_ft still applies. true when a new one leaves it out; left out of a change, it stays as it was. |
| `mode` | string | yes | one of `hearing`, `overhead`, `military` | hearing: probably loud enough to hear from the zone. overhead: the path crosses the zone. military: like hearing, for military aircraft only. |
| `name` | string | yes | 1 to 80 characters |  |
| `points` | array of object | no |  | A polygon's 3-100 corners in order, the first not repeated. |
| `points[].lat` | number | yes |  |  |
| `points[].lon` | number | yes |  |  |
| `push` | boolean | yes |  | Send to your own devices. |
| `pushover` | boolean or null | no |  | Send through Pushover. Left out of a change, it stays as it was. |
| `quiet_from` | string | no |  | HH:MM. Alerts from here to quiet_to are kept in the history and not sent. |
| `quiet_to` | string | no |  | HH:MM, which may be the next morning. |
| `radius_m` | number | no | 0 to 80000 | Meters, 50 to 80000. How large the place is, not how far to look: aircraft are looked for as far out as the warning time needs. |
| `sensitivity` | integer or null | no | 1 to 5 | A round number in place of heard_above_db, which wins when both are sent: 1 only what is loud (60 dB), 3 normal (48 dB), 5 anything that might be made out (36 dB). |
| `shape` | string | yes | one of `circle`, `polygon`, `follow` | circle needs center and radius_m, polygon needs points, follow needs radius_m and goes where POST /api/location says you are. |
| `sound` | string or null | no | at most 64 characters | What Pushover plays: an id from GET /api/notifications/pushover/sounds (notifications_pushover_sounds over MCP), or empty for your usual one. A quiet alert plays nothing. Left out of a change, it stays as it was. |
| `steady_anyway_seconds` | integer or null | no | 0 to 300 | For steady_only: count an aircraft that is still turning once it looks to be this many seconds away or less. 0, which a new one that leaves it out gets, is never; left out of a change, it stays as it was. |
| `steady_only` | boolean or null | no |  | Wait for an aircraft that is turning to straighten toward the zone, unless it is so close that it passes however the turn ends. true when a new one leaves it out; left out of a change, it stays as it was. |
| `steady_turn_seconds` | integer or null | no | 5 to 180 | For steady_only: it has to pass whether its turn ends now or goes on for up to this many seconds. Lower alerts earlier and is wrong more often. 90 when a new one leaves it out; left out of a change, it stays as it was. |
| `there_distance_m` | number or null | no | 10 to 5000 | For arrive: how near the middle, in meters. 61 (200 feet) when left out. |
| `there_keep_gps` | boolean | no |  | true leaves your follow zones on while you are there too. Otherwise they pause, those of the device that got there and those of any device. |
| `there_on` | string or null | no | one of `enter`, `arrive` | For there, when you count as there. enter, the usual: as soon as you cross into the zone. arrive: once you have stayed near its middle. Either way you have left once you are at least 50 m outside. Only read with alert_when, like the three below. |
| `there_seconds` | integer or null | no | 0 to 600 | For arrive: how long to stay near it. 10 when left out. |
| `time_zone` | string | no |  | The time zone of the quiet hours and windows, such as America/New_York. |
| `urgency` | string or null | no | one of `quiet`, `normal`, `high`, `emergency` | How hard Pushover and iPB try to be noticed. quiet makes no sound, high gets through Pushover's quiet hours, emergency repeats until you acknowledge it or the aircraft has passed. high when a new one leaves it out; left out of a change, it stays as it was. |
| `watch_minutes` | integer | no | 0 to 1440 | How long the page's Go button watches the zone for. 60 when left out. It starts nothing itself. |
| `windows` | array of object | no |  | The times for times, 1 to 10. They need time_zone. |
| `windows[].days` | array of integer | yes |  | The days it starts on: 0 is Sunday, 6 Saturday. |
| `windows[].from` | string | yes |  | HH:MM. |
| `windows[].to` | string | yes |  | HH:MM. When it is not after from, it is the next day's. |

**Reply 200**: Success

[`Zone`](#zone).

### GET /api/zones/{zone_id}/analysis

What usually flies near one of your zones

Learned from every aircraft that came near the zone while it was watched: the busy hours, the most seen types, callsigns and aircraft, and the flights that keep coming at about the same time, with when each is expected next. Rates are for the time watched, so hours the zone was off do not count as quiet. Moving the zone starts it over.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`zone_analysis`](mcp.md#zone_analysis) |
| Errors | 400, 401, 404, 409, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `zone_id` | path | string | yes |  | The zone's id, from GET /api/zones (zones_list over MCP). |
| `days` | query | integer | no | 0 to 365 | How many days back to look, 30 without it. Nothing is kept longer than flyover.traffic_days. |
| `within_m` | query | number or null | no | 0 to 16100 | How close to the zone's edge an aircraft must have come to count, in meters: 0 is over the zone, and 5000 without it. |
| `time_zone` | query | string | no | at most 64 characters | Whose clock the hours and weekdays go by, such as America/New_York. UTC without it. |

**Reply 200**: Success

[`ZoneAnalysis`](#zoneanalysis).

### POST /api/zones/{zone_id}/delete

Delete a zone

It can be put back for 10 minutes.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`zones_delete`](mcp.md#zones_delete) |
| Errors | 400, 401, 403, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `zone_id` | path | string | yes |  | The zone's id, from GET /api/zones (zones_list over MCP). |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ok` | boolean | yes |  |  |

### POST /api/zones/{zone_id}/leave

Say that you have left a zone

For a zone whose alert_when is there: it stops alerting, and your follow zones carry on, as if a position had shown you leaving. While positions still come from inside, it stays off until they have shown you leave and come back.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`zones_leave`](mcp.md#zones_leave) |
| Errors | 400, 401, 403, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `zone_id` | path | string | yes |  | The zone's id, from GET /api/zones (zones_list over MCP). |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |

**Reply 200**: Success

[`Zone`](#zone).

### POST /api/zones/{zone_id}/restore

Put a deleted zone back

Undoes a delete from the last 10 minutes.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`zones_restore`](mcp.md#zones_restore) |
| Errors | 400, 401, 403, 404, 409, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `zone_id` | path | string | yes |  | The zone's id, from GET /api/zones (zones_list over MCP). |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ok` | boolean | yes |  |  |

### POST /api/zones/{zone_id}/switch

Turn a zone on or off for a while

After that long it goes back by itself to what it would have been: a zone that is on until five and is turned off for half an hour comes back on, and still goes off at five. A zone whose alert_when is times or started alerts about everything while it is turned on this way, in quiet hours too. switch_at says when it goes back; for started, watch_until does.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`zones_switch`](mcp.md#zones_switch) |
| Errors | 400, 401, 403, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `zone_id` | path | string | yes |  | The zone's id, from GET /api/zones (zones_list over MCP). |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `enabled` | boolean | yes |  | true turns it on for that long, false off. |
| `minutes` | integer | yes | 1 to 525600 | How long from now, up to 365 days. |

**Reply 200**: Success

[`Zone`](#zone).

### POST /api/zones/{zone_id}/watch

Watch a zone for a while

For that long, the zone alerts about every aircraft that reaches it, whatever its alert_when says, and in quiet hours. Then it goes back to its settings by itself. A zone that is switched off stays off. The server does the watching: no page needs to stay open, except for a zone that follows you. Starting again replaces the time that was left.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`zones_watch`](mcp.md#zones_watch) |
| Errors | 400, 401, 403, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `zone_id` | path | string | yes |  | The zone's id, from GET /api/zones (zones_list over MCP). |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `minutes` | integer | yes | 0 to 525600 | How long to watch from now, up to 365 days. 0 stops. |

**Reply 200**: Success

[`Zone`](#zone).

## Instances

| Method | Path | Summary | Who may call |
|---|---|---|---|
| POST | [`/api/owner/control`](#post-apiownercontrol) | Go back to the Instances screen | browser session only, the owner |
| GET | [`/api/owner/instances`](#get-apiownerinstances) | Every instance | browser session or API key, admins |
| POST | [`/api/owner/instances`](#post-apiownerinstances) | Create an instance | browser session or API key, admins |
| POST | [`/api/owner/instances/legacy-credentials/end`](#post-apiownerinstanceslegacy-credentialsend) | Stop credentials from before instances working | browser session only, the owner |
| GET | [`/api/owner/instances/{iid}/accounts`](#get-apiownerinstancesiidaccounts) | An instance's accounts | browser session only, the owner |
| POST | [`/api/owner/instances/{iid}/admins`](#post-apiownerinstancesiidadmins) | Appoint or remove an instance admin | browser session or API key, admins |
| POST | [`/api/owner/instances/{iid}/archive`](#post-apiownerinstancesiidarchive) | Archive an instance | browser session only, the owner |
| POST | [`/api/owner/instances/{iid}/auth-overrides`](#post-apiownerinstancesiidauth-overrides) | Tighten sign-in for one instance | browser session only, the owner |
| POST | [`/api/owner/instances/{iid}/enter`](#post-apiownerinstancesiidenter) | Go into an instance as its owner | browser session only, the owner |
| POST | [`/api/owner/instances/{iid}/export`](#post-apiownerinstancesiidexport) | Download one instance | browser session only, the owner |
| POST | [`/api/owner/instances/{iid}/limits`](#post-apiownerinstancesiidlimits) | Set an instance's limits | browser session only, the owner |
| POST | [`/api/owner/instances/{iid}/rename`](#post-apiownerinstancesiidrename) | Rename an instance | browser session or API key, admins |
| POST | [`/api/owner/instances/{iid}/restore`](#post-apiownerinstancesiidrestore) | Bring an archived instance back | browser session only, the owner |
| POST | [`/api/owner/instances/{iid}/users/{user_id}/move`](#post-apiownerinstancesiidusersuser_idmove) | Move an account to another instance | browser session or API key, admins |
| GET | [`/api/owner/storage`](#get-apiownerstorage) | The disk, and each instance's share | browser session only, the owner |

### POST /api/owner/control

Go back to the Instances screen

|  |  |
|---|---|
| Who may call | browser session only, the owner |
| Errors | 400, 403, 404, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `expires_at` | string (date-time) or null | yes |  | null when it never expires. |
| `expires_in_seconds` | integer | yes |  | 0 when it never expires. |
| `login_path` | string | yes |  | Path of the login link. A credential: treat it like a password. |
| `max_uses` | integer | yes |  | 0 when unlimited. |
| `unlimited` | boolean | yes |  |  |

### GET /api/owner/instances

Every instance

Every instance, for the owner's session in control, or a service account's admin key in control (ProjectPortal's).

|  |  |
|---|---|
| Who may call | browser session or API key, admins |
| MCP tool | None, HTTP only: For ProjectPortal's control key, which calls the HTTP API; an MCP connection works inside one instance. |
| Errors | 401, 403, 404, 429, 503 |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `instances` | array of [`Instance`](#instance) | yes |  |  |
| `legacy_credentials` | boolean | yes |  | Links, keys and browsers from before instances still work in the instance they were moved into. |
| `legacy_instance` | string | no |  | The instance they work in. |
| `legacy_used_30d` | integer or null | no |  | How many of them were used in the last 30 days: sessions, keys and links, each counted once. Only while they still work. |

### POST /api/owner/instances

Create an instance

Makes an instance and its first instance admin, and answers that admin's one-use login link. For the owner's session in control, or a service account's admin key in control (ProjectPortal's); a key also gets portal_key, an admin key for a service account of the same name inside the new instance, lasting as long as the calling key.

|  |  |
|---|---|
| Who may call | browser session or API key, admins |
| MCP tool | None, HTTP only: For ProjectPortal's control key, which calls the HTTP API; an MCP connection works inside one instance. |
| Errors | 400, 401, 403, 404, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `admin_name` | string | no | at most 80 characters | Name of its first instance admin. Defaults to Instance admin. |
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `name` | string | yes | 1 to 80 characters | The instance's name. Only the owner sees it. |

**Reply 201**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `admin_user_id` | integer | yes |  |  |
| `expires_at` | string (date-time) or null | yes |  | null when it never expires. |
| `expires_in_seconds` | integer | yes |  | 0 when it never expires. |
| `iid` | string | yes |  |  |
| `login_path` | string | yes |  | Path of the login link. A credential: treat it like a password. |
| `max_uses` | integer | yes |  | 0 when unlimited. |
| `portal_key` | [`NewAPIKey`](#newapikey) or null | no |  | Only when a control key made the instance: an admin key, shown only now, for a service account of the same name inside it. |
| `unlimited` | boolean | yes |  |  |

### POST /api/owner/instances/legacy-credentials/end

Stop credentials from before instances working

|  |  |
|---|---|
| Who may call | browser session only, the owner |
| Errors | 400, 403, 404, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ok` | boolean | yes |  |  |

### GET /api/owner/instances/{iid}/accounts

An instance's accounts

|  |  |
|---|---|
| Who may call | browser session only, the owner |
| Errors | 400, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `iid` | path | string | yes |  | The instance's id. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `users` | array of [`User`](#user) | yes |  |  |

### POST /api/owner/instances/{iid}/admins

Appoint or remove an instance admin

Makes an account of an instance its instance admin (on: true), or an admin again (on: false). For the owner's session in control, or a service account's admin key in control (ProjectPortal's).

|  |  |
|---|---|
| Who may call | browser session or API key, admins |
| MCP tool | None, HTTP only: For ProjectPortal's control key, which calls the HTTP API; an MCP connection works inside one instance. |
| Errors | 400, 401, 403, 404, 409, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `iid` | path | string | yes |  | The instance's id. |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `on` | boolean | yes |  | true makes the account an instance admin; false makes it an admin. |
| `user_id` | integer | yes | at least 1 |  |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ok` | boolean | yes |  |  |

### POST /api/owner/instances/{iid}/archive

Archive an instance

|  |  |
|---|---|
| Who may call | browser session only, the owner |
| Errors | 400, 403, 404, 410, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `iid` | path | string | yes |  | The instance's id. |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ok` | boolean | yes |  |  |

### POST /api/owner/instances/{iid}/auth-overrides

Tighten sign-in for one instance

|  |  |
|---|---|
| Who may call | browser session only, the owner |
| Errors | 400, 403, 404, 410, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `iid` | path | string | yes |  | The instance's id. |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `api_keys_off` | boolean | no |  |  |
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `invite_links_off` | boolean | no |  |  |
| `passwords_off` | boolean | no |  |  |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ok` | boolean | yes |  |  |

### POST /api/owner/instances/{iid}/enter

Go into an instance as its owner

|  |  |
|---|---|
| Who may call | browser session only, the owner |
| Errors | 400, 403, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `iid` | path | string | yes |  | The instance's id. |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `expires_at` | string (date-time) or null | yes |  | null when it never expires. |
| `expires_in_seconds` | integer | yes |  | 0 when it never expires. |
| `login_path` | string | yes |  | Path of the login link. A credential: treat it like a password. |
| `max_uses` | integer | yes |  | 0 when unlimited. |
| `unlimited` | boolean | yes |  |  |

### POST /api/owner/instances/{iid}/export

Download one instance

|  |  |
|---|---|
| Who may call | browser session only, the owner |
| Errors | 400, 403, 404, 410, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `iid` | path | string | yes |  | The instance's id. |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `include_key` | boolean | no |  | Put the instance's own key in the file, so it opens without this container. Never secret.key. |

**Reply 200**: Success

Text, as `application/gzip`.

### POST /api/owner/instances/{iid}/limits

Set an instance's limits

|  |  |
|---|---|
| Who may call | browser session only, the owner |
| Errors | 400, 403, 404, 410, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `iid` | path | string | yes |  | The instance's id. |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `max_accounts` | integer | yes | at least 0 | Accounts allowed. 0 uses the server's default. |
| `requests_per_minute` | integer | yes | at least 0 | Requests per minute. 0 uses the server's default. |
| `storage_bytes` | integer | yes | at least 0 | File bytes allowed. 0 uses the server's default. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ok` | boolean | yes |  |  |

### POST /api/owner/instances/{iid}/rename

Rename an instance

Renames an instance. For the owner's session in control, or a service account's admin key in control (ProjectPortal's).

|  |  |
|---|---|
| Who may call | browser session or API key, admins |
| MCP tool | None, HTTP only: For ProjectPortal's control key, which calls the HTTP API; an MCP connection works inside one instance. |
| Errors | 400, 401, 403, 404, 410, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `iid` | path | string | yes |  | The instance's id. |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `name` | string | yes | 1 to 80 characters |  |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ok` | boolean | yes |  |  |

### POST /api/owner/instances/{iid}/restore

Bring an archived instance back

|  |  |
|---|---|
| Who may call | browser session only, the owner |
| Errors | 400, 403, 404, 409, 410, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `iid` | path | string | yes |  | The instance's id. |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ok` | boolean | yes |  |  |

### POST /api/owner/instances/{iid}/users/{user_id}/move

Move an account to another instance

Moves one account of instance iid, with everything it made, into instance to_iid of this container, in one step: the export and import of an account's data, inside the server, with no size cap. Records get new ids, names clash by on_name_clash, files are sealed again under the target's keys. Without into_user_id the move creates the receiving account; unless keep_source, the source account is deleted once the move has committed. 404 for an instance or account that is not there; 400 when to_iid is iid; 503 instance_offline, 410 instance_purged or 409 for an archived instance; 409 owner_seat for an owner seat, 409 for a service account, 409 instance_full past the target's max_accounts, 409 for a username the target already has; 413 instance_quota past its storage. For the owner's session in control, or a service account's admin key in control (ProjectPortal's).

|  |  |
|---|---|
| Who may call | browser session or API key, admins |
| MCP tool | None, HTTP only: For ProjectPortal's control key, which calls the HTTP API; an MCP connection works inside one instance. |
| Errors | 400, 401, 403, 404, 409, 410, 413, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `iid` | path | string | yes |  | The instance's id. |
| `user_id` | path | integer | yes | at least 1 | The account to move, in instance iid. |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `dry_run` | boolean | no |  | true runs the whole move and keeps nothing: nothing is created, imported or deleted. |
| `into_user_id` | integer | no |  | An account of to_iid to merge into. Left out, the move creates one with the source's display name, role, expiry and username. |
| `keep_source` | boolean | no |  | true leaves the source account where it is; by default it is deleted once the move has committed. |
| `on_name_clash` | string | no |  | A record whose name the receiving account already has: suffix (the default), merge or skip, as the import's. |
| `to_iid` | string | yes |  | The instance it moves to, another of this container's. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `created` | boolean | yes |  | true when the move made the receiving account (or would have, on a dry run). |
| `dry_run` | boolean | yes |  |  |
| `not_transferred` | array of [`UserDataNotCopied`](#userdatanotcopied) | yes |  | The kinds of record that did not move, and why. |
| `parts` | array of [`TransferPart`](#transferpart) | yes |  | What each part imported, in the order the app registered them. |
| `source_deleted` | boolean | yes |  | false with keep_source, on a dry run, or when the delete after the move failed: then the account is in both instances until it is deleted. |
| `user_id` | integer | yes |  | The receiving account in to_iid; 0 on a dry run that would have created one. |

### GET /api/owner/storage

The disk, and each instance's share

|  |  |
|---|---|
| Who may call | browser session only, the owner |
| Errors | 404, 429, 503 |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `disk_free_bytes` | integer | no |  | Left out where the system will not say. |
| `disk_total_bytes` | integer | no |  | Left out where the system will not say. |
| `instances` | array of object | yes |  |  |
| `instances[].bytes` | integer | yes |  | Everything in the instance's folder: database, files and log. |
| `instances[].iid` | string | yes |  |  |

## Maps

| Method | Path | Summary | Who may call |
|---|---|---|---|
| GET | [`/api/saved-maps`](#get-apisaved-maps) | List your maps | browser session or API key, anyone signed in |
| POST | [`/api/saved-maps`](#post-apisaved-maps) | Create a map | browser session or API key, anyone signed in |
| POST | [`/api/saved-maps/{map_id}`](#post-apisaved-mapsmap_id) | Change a map | browser session or API key, anyone signed in |
| POST | [`/api/saved-maps/{map_id}/delete`](#post-apisaved-mapsmap_iddelete) | Delete a map | browser session or API key, anyone signed in |
| POST | [`/api/saved-maps/{map_id}/items`](#post-apisaved-mapsmap_iditems) | Put a zone or plane alert on a map, or take it off | browser session or API key, anyone signed in |
| POST | [`/api/saved-maps/{map_id}/link`](#post-apisaved-mapsmap_idlink) | Say who can open a map, and at what address | browser session or API key, anyone signed in |
| POST | [`/api/saved-maps/{map_id}/restore`](#post-apisaved-mapsmap_idrestore) | Put a deleted map back | browser session or API key, anyone signed in |
| GET | [`/api/shared-maps/{ending}`](#get-apishared-mapsending) | A map someone shared | anyone |
| GET | [`/api/shared-maps/{ending}/aircraft`](#get-apishared-mapsendingaircraft) | Aircraft on a map someone shared | anyone |
| POST | [`/api/shared-maps/{ending}/copy`](#post-apishared-mapsendingcopy) | Copy a shared map to your own | browser session or API key, anyone signed in |

### GET /api/saved-maps

List your maps

Each shows some of your zones and plane alerts. A map changes nothing about what alerts you.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`saved_maps_list`](mcp.md#saved_maps_list) |
| Errors | 400, 401, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `limit` | query | integer | no | 1 to 1000; default `200` | Rows to return. Default 200. |
| `offset` | query | integer | no | at least 0 | Rows to skip: the next value of the previous page. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `maps` | array of [`SavedMap`](#savedmap) | yes |  |  |
| `max` | integer | yes |  | The most one person may have. |
| `next` | integer or null | yes |  | Offset of the next page, or null on the last one. |
| `total` | integer | yes |  |  |

### POST /api/saved-maps

Create a map

It starts private.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`saved_maps_create`](mcp.md#saved_maps_create) |
| Errors | 400, 401, 403, 404, 409, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `name` | string | yes | 1 to 80 characters |  |
| `plane_alert_ids` | array of string | no |  | Your plane alerts that are on it, from GET /api/plane-alerts (plane_alerts_list over MCP). |
| `view` | [`MapView`](#mapview) | yes |  | The part of the world it opens on. West is more than east when it crosses the 180th meridian. |
| `zone_ids` | array of string | no |  | Your zones that are on it, from GET /api/zones (zones_list over MCP). A zone can be on several maps. |

**Reply 201**: Success

[`SavedMap`](#savedmap).

### POST /api/saved-maps/{map_id}

Change a map

Replaces its name, its view and both lists, so send them all.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`saved_maps_update`](mcp.md#saved_maps_update) |
| Errors | 400, 401, 403, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `map_id` | path | string | yes |  | The map's id, from GET /api/saved-maps (saved_maps_list over MCP). |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `name` | string | yes | 1 to 80 characters |  |
| `plane_alert_ids` | array of string | no |  | Your plane alerts that are on it, from GET /api/plane-alerts (plane_alerts_list over MCP). |
| `view` | [`MapView`](#mapview) | yes |  | The part of the world it opens on. West is more than east when it crosses the 180th meridian. |
| `zone_ids` | array of string | no |  | Your zones that are on it, from GET /api/zones (zones_list over MCP). A zone can be on several maps. |

**Reply 200**: Success

[`SavedMap`](#savedmap).

### POST /api/saved-maps/{map_id}/delete

Delete a map

Its zones and plane alerts stay as they are. It can be put back for 10 minutes.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`saved_maps_delete`](mcp.md#saved_maps_delete) |
| Errors | 400, 401, 403, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `map_id` | path | string | yes |  | The map's id, from GET /api/saved-maps (saved_maps_list over MCP). |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ok` | boolean | yes |  |  |

### POST /api/saved-maps/{map_id}/items

Put a zone or plane alert on a map, or take it off

The zone or plane alert itself stays as it is, on the map or off it.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`saved_maps_set_item`](mcp.md#saved_maps_set_item) |
| Errors | 400, 401, 403, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `map_id` | path | string | yes |  | The map's id, from GET /api/saved-maps (saved_maps_list over MCP). |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `on` | boolean | yes |  | True to put it on the map, false to take it off. |
| `plane_alert_id` | string | no | at most 64 characters | One of your plane alerts. |
| `zone_id` | string | no | at most 64 characters | One of your zones. Give this or plane_alert_id. |

**Reply 200**: Success

[`SavedMap`](#savedmap).

### POST /api/saved-maps/{map_id}/link

Say who can open a map, and at what address

Whoever opens it can look and change nothing. They see the names and places of its zones, so a zone named after an address shows it.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`saved_maps_share`](mcp.md#saved_maps_share) |
| Errors | 400, 401, 403, 404, 409, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `map_id` | path | string | yes |  | The map's id, from GET /api/saved-maps (saved_maps_list over MCP). |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `access` | string | yes | one of `private`, `signed_in`, `anyone` | Who can open it besides you, and never change it. They see the names and places of the zones on it, except those that follow you, and the aircraft there. They are never told whose map it is or how you are alerted. |
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `ending` | string or null | no | at most 40 characters | The end of its address: 3-40 lowercase letters, digits and dashes, or empty for a new random one. A simple one can be guessed. Left out, it stays. The address it had stops working at once. |

**Reply 200**: Success

[`SavedMap`](#savedmap).

### POST /api/saved-maps/{map_id}/restore

Put a deleted map back

Undoes a delete from the last 10 minutes. Its address and who can open it are as they were.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`saved_maps_restore`](mcp.md#saved_maps_restore) |
| Errors | 400, 401, 403, 404, 409, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `map_id` | path | string | yes |  | The map's id, from GET /api/saved-maps (saved_maps_list over MCP). |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ok` | boolean | yes |  |  |

### GET /api/shared-maps/{ending}

A map someone shared

Its zones and where it opens. A map that is not there and one you may not see answer the same.

|  |  |
|---|---|
| Who may call | anyone |
| Errors | 400, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `ending` | path | string | yes | at most 40 characters | The end of the map's address. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `airports` | array of [`Airport`](#airport) | yes |  |  |
| `name` | string | yes |  |  |
| `version` | string | yes |  | Changes when anything above does. GET /api/shared-maps/{ending}/aircraft has it too. |
| `view` | [`MapView`](#mapview) | yes |  |  |
| `zones` | array of [`SharedZone`](#sharedzone) | yes |  |  |

### GET /api/shared-maps/{ending}/aircraft

Aircraft on a map someone shared

Every aircraft in the part of the world the map opens on, and any on its way to one of its zones. One answer serves everybody for 5 seconds.

|  |  |
|---|---|
| Who may call | anyone |
| Errors | 400, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `ending` | path | string | yes | at most 40 characters | The end of the map's address. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `aircraft` | array of [`SharedAircraft`](#sharedaircraft) | yes |  |  |
| `complete` | boolean | yes |  |  |
| `credits` | array of [`DataCredit`](#datacredit) | yes |  |  |
| `looking` | boolean | yes |  |  |
| `version` | string | yes |  |  |
| `working` | boolean | yes |  |  |

### POST /api/shared-maps/{ending}/copy

Copy a shared map to your own

You get a private map with zones in the same places, switched off, with the usual settings. Plane alerts are not copied.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`shared_maps_copy`](mcp.md#shared_maps_copy) |
| Errors | 400, 401, 403, 404, 409, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `ending` | path | string | yes | at most 40 characters | The end of the map's address. |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |

**Reply 201**: Success

[`SavedMap`](#savedmap).

## Notifications

| Method | Path | Summary | Who may call |
|---|---|---|---|
| GET | [`/api/notifications`](#get-apinotifications) | How alerts reach you | browser session or API key, anyone signed in |
| POST | [`/api/notifications/devices/{device_id}/delete`](#post-apinotificationsdevicesdevice_iddelete) | Stop alerts to a device | browser session or API key, anyone signed in |
| POST | [`/api/notifications/ipb-key`](#post-apinotificationsipb-key) | Set your iPB key | browser session or API key, anyone signed in |
| POST | [`/api/notifications/pushover`](#post-apinotificationspushover) | Set up Pushover | browser session or API key, anyone signed in |
| GET | [`/api/notifications/pushover/sounds`](#get-apinotificationspushoversounds) | List the sounds Pushover can play | browser session or API key, anyone signed in |
| POST | [`/api/notifications/test`](#post-apinotificationstest) | Send yourself a test | browser session or API key, anyone signed in |
| POST | [`/api/notifications/units`](#post-apinotificationsunits) | Choose miles or kilometers | browser session or API key, anyone signed in |
| POST | [`/api/notifications/use-everywhere`](#post-apinotificationsuse-everywhere) | Switch a way to send on or off for all your zones | browser session or API key, anyone signed in |
| GET | [`/api/push/key`](#get-apipushkey) | The key a browser subscribes with | browser session only, anyone signed in |
| POST | [`/api/push/subscribe`](#post-apipushsubscribe) | Add this browser | browser session only, anyone signed in |
| POST | [`/api/push/unsubscribe`](#post-apipushunsubscribe) | Remove this browser | browser session only, anyone signed in |

### GET /api/notifications

How alerts reach you

Your devices, your units, and whether Pushover and iPB are set up.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`notifications_get`](mcp.md#notifications_get) |
| Errors | 401, 429, 503 |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `devices` | array of [`PushDevice`](#pushdevice) | yes |  |  |
| `ipb_key_set` | boolean | yes |  | You have saved your iPB user key. It is never shown again. |
| `ipb_ready` | boolean | yes |  | The owner has connected an iPB server. |
| `pushover_key_set` | boolean | yes |  | You have saved your Pushover user key. It is never shown again. |
| `pushover_on` | boolean | yes |  | False when Pushover is switched off on this server. |
| `pushover_ready` | boolean | yes |  | Alerts can be sent to you through Pushover. |
| `pushover_server_token` | boolean | yes |  | The owner has set an app token, so your user key is all you need. |
| `pushover_token_set` | boolean | yes |  | You have saved an app token of your own, which is used in place of the server's. |
| `units` | string | yes | one of `us`, `metric` |  |

### POST /api/notifications/devices/{device_id}/delete

Stop alerts to a device

Forgets one of your devices. Alerts can be switched on again from that device.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`notifications_remove_device`](mcp.md#notifications_remove_device) |
| Errors | 400, 401, 403, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `device_id` | path | string | yes |  | The device's id, from GET /api/notifications (notifications_get over MCP). |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ok` | boolean | yes |  |  |

### POST /api/notifications/ipb-key

Set your iPB key

Where iPB sends your alerts. It is stored encrypted and never shown again.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`notifications_set_ipb_key`](mcp.md#notifications_set_ipb_key) |
| Errors | 400, 401, 403, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `key` | string | yes | at most 200 characters | Your user key or a group key, from iPB. Empty removes it. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ok` | boolean | yes |  |  |

### POST /api/notifications/pushover

Set up Pushover

Where Pushover sends your alerts. What you send is checked with Pushover first, stored encrypted and never shown again.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`notifications_set_pushover`](mcp.md#notifications_set_pushover) |
| Errors | 400, 401, 403, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `key` | string or null | no | at most 200 characters | Your user key or a group key, from pushover.net. Empty removes it; left out, the saved one stays. |
| `token` | string or null | no | at most 200 characters | An app token of your own, to use in place of the server's. Empty removes it; left out, the saved one stays. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `checked` | boolean | yes |  | Pushover confirmed the key and token. False when it could not be asked, or there was nothing to ask about. |
| `ok` | boolean | yes |  |  |

### GET /api/notifications/pushover/sounds

List the sounds Pushover can play

For the sound of a zone: the ones uploaded at pushover.net for the app token your alerts are sent with, then Pushover's own.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`notifications_pushover_sounds`](mcp.md#notifications_pushover_sounds) |
| Errors | 401, 429, 503 |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `complete` | boolean | yes |  | False when Pushover could not be asked, so any that were uploaded are missing. |
| `sounds` | array of [`PushoverSound`](#pushoversound) | yes |  |  |

### POST /api/notifications/test

Send yourself a test

Sends to every device you added, to Pushover and to iPB, or only the one named, and says how each one went.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`notifications_test`](mcp.md#notifications_test) |
| Errors | 400, 401, 403, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `channel` | string | no | one of `push`, `pushover`, `ipb` | Try only this one. Left out, all of them. |
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `sound` | string | no | at most 64 characters | What Pushover plays for it, as in a zone's sound. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `outcomes` | array of [`NotificationOutcome`](#notificationoutcome) | yes |  | One for each device, Pushover and iPB. Empty when there is nothing to send to. |

### POST /api/notifications/units

Choose miles or kilometers

The units your alerts and the web page are written in.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`notifications_set_units`](mcp.md#notifications_set_units) |
| Errors | 400, 401, 403, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `units` | string | yes | one of `us`, `metric` | us is miles and feet, metric is kilometers and meters. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ok` | boolean | yes |  |  |

### POST /api/notifications/use-everywhere

Switch a way to send on or off for all your zones

For every zone you have, or only those named. Says which ones it changed, so that sending those back with the opposite undoes it.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`notifications_use_everywhere`](mcp.md#notifications_use_everywhere) |
| Errors | 400, 401, 403, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `channel` | string | yes | one of `push`, `pushover`, `ipb` |  |
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `on` | boolean | yes |  |  |
| `zone_ids` | array of string | no |  | Only these zones. Left out, all your zones. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `zone_ids` | array of string | yes |  | The zones this changed. |

### GET /api/push/key

The key a browser subscribes with

|  |  |
|---|---|
| Who may call | browser session only, anyone signed in |
| Errors | 401, 403, 429, 503 |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `public_key` | string | yes |  |  |

### POST /api/push/subscribe

Add this browser

|  |  |
|---|---|
| Who may call | browser session only, anyone signed in |
| Errors | 400, 401, 403, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `auth` | string | yes | 1 to 200 characters |  |
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `endpoint` | string | yes | 1 to 2000 characters |  |
| `p256dh` | string | yes | 1 to 200 characters |  |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ok` | boolean | yes |  |  |

### POST /api/push/unsubscribe

Remove this browser

|  |  |
|---|---|
| Who may call | browser session only, anyone signed in |
| Errors | 400, 401, 403, 404, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `endpoint` | string | yes | 1 to 2000 characters |  |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ok` | boolean | yes |  |  |

## Sources

| Method | Path | Summary | Who may call |
|---|---|---|---|
| GET | [`/api/admin/sources`](#get-apiadminsources) | The instance's keys for aircraft sources | browser session or API key, admins |
| POST | [`/api/admin/sources/{name}/key`](#post-apiadminsourcesnamekey) | Set the instance's key for a source | browser session or API key, admins |
| GET | [`/api/sources`](#get-apisources) | Your aircraft sources | browser session or API key, anyone signed in |
| POST | [`/api/sources/shared`](#post-apisourcesshared) | Choose whether you see shared positions | browser session or API key, anyone signed in |
| POST | [`/api/sources/{name}/enabled`](#post-apisourcesnameenabled) | Choose whether a source is used for you | browser session or API key, anyone signed in |
| POST | [`/api/sources/{name}/key`](#post-apisourcesnamekey) | Set your own key for a source | browser session or API key, anyone signed in |

### GET /api/admin/sources

The instance's keys for aircraft sources

The aircraft sources that take a key, and whether this instance has one for everyone in it. A key itself is never shown.

|  |  |
|---|---|
| Who may call | browser session or API key, admins |
| MCP tool | [`admin_sources_list`](mcp.md#admin_sources_list) |
| Errors | 401, 403, 404, 429, 503 |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `sources` | array of [`SourceKey`](#sourcekey) | yes |  |  |

### POST /api/admin/sources/{name}/key

Set the instance's key for a source

Used for everyone in this instance who has no key of their own, in place of the server's. It is stored encrypted and never shown again. An empty key removes it.

|  |  |
|---|---|
| Who may call | browser session or API key, admins |
| MCP tool | [`admin_sources_set_key`](mcp.md#admin_sources_set_key) |
| Errors | 400, 401, 403, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `name` | path | string | yes |  | The source's name, as the list of sources gives it. |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `key` | string | yes | at most 512 characters | Stored encrypted and never shown again. Empty removes it. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ok` | boolean | yes |  |  |

### GET /api/sources

Your aircraft sources

Every aircraft source, whether you chose it, and whose key is used for you: yours, else your instance's, else the server's. A key itself is never shown.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`sources_list`](mcp.md#sources_list) |
| Errors | 401, 404, 429, 503 |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `shared` | boolean | yes |  | You also see positions from sources you did not choose, when they were asked for someone else on this server. |
| `sources` | array of [`SourceKey`](#sourcekey) | yes |  |  |

### POST /api/sources/shared

Choose whether you see shared positions

On, as it is at first, you also see positions from sources you did not choose, when they were asked for someone else on this server. Off, your map and your alerts use only the sources you chose.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`sources_set_shared`](mcp.md#sources_set_shared) |
| Errors | 400, 401, 403, 404, 429, 503 |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `enabled` | boolean | yes |  |  |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ok` | boolean | yes |  |  |

### POST /api/sources/{name}/enabled

Choose whether a source is used for you

Any number can be chosen; the freshest position of each aircraft is used. This changes nothing for anyone else, and a source the server's owner switched off stays off. Refused when it would leave you with no source and no shared positions.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`sources_set_enabled`](mcp.md#sources_set_enabled) |
| Errors | 400, 401, 403, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `name` | path | string | yes |  | The source's name, as the list of sources gives it. |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `enabled` | boolean | yes |  |  |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ok` | boolean | yes |  |  |

### POST /api/sources/{name}/key

Set your own key for a source

Your zones are then asked about with your key instead of a shared one. It is stored encrypted and never shown again. An empty key removes it, and the shared one is used again if there is one.

|  |  |
|---|---|
| Who may call | browser session or API key, anyone signed in |
| MCP tool | [`sources_set_key`](mcp.md#sources_set_key) |
| Errors | 400, 401, 403, 404, 429, 503 |

**Parameters**

| Name | In | Type | Required | Limits | Description |
|---|---|---|---|---|---|
| `name` | path | string | yes |  | The source's name, as the list of sources gives it. |

**Request body**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `csrf_token` | string | no |  | From GET /api/me. Browser sessions only. |
| `key` | string | yes | at most 512 characters | Stored encrypted and never shown again. Empty removes it. |

**Reply 200**: Success

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ok` | boolean | yes |  |  |

## Schemas

The shapes the routes above refer to by name.

### APIKey

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `agent_key` | boolean | yes |  | A short-lived key another key made for itself (POST /api/keys/self/mint), usually an agent on MCP. |
| `created_at` | string (date-time) | yes |  |  |
| `created_by` | integer | no |  | The admin who made this key for its owner. Absent if the owner made it. |
| `created_by_name` | string | no |  |  |
| `display_name` | string | no |  | The key's owner. On the admin list only. |
| `expired` | boolean | yes |  |  |
| `expires_at` | string (date-time) | no |  |  |
| `id` | string | yes |  |  |
| `last_used_at` | string (date-time) | no |  |  |
| `live` | boolean | yes |  |  |
| `may_mint_keys` | boolean | yes |  | Whether this key may make keys for other accounts. Only the owner, or an instance admin on their own key, switches it on. |
| `may_sign_in` | boolean | yes |  | Whether this key may make a login link for its own account. |
| `minted_by_key` | string | yes |  | The key that made this one, or empty. Revoking that key revokes this one. |
| `name` | string | yes |  |  |
| `revoked` | boolean | yes |  |  |
| `revoked_at` | string (date-time) | no |  |  |
| `role` | string | yes | one of `admin`, `user`, `viewer` |  |
| `user_id` | integer | yes |  |  |

### AgentKey

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `agent_key` | boolean | yes |  | A short-lived key another key made for itself (POST /api/keys/self/mint), usually an agent on MCP. |
| `api_doc_url` | string | no |  | The API reference as Markdown; read it with the same Authorization header. |
| `base_url` | string | yes |  | This server's address. Every route in the API reference is under it. |
| `created_at` | string (date-time) | yes |  |  |
| `created_by` | integer | no |  | The admin who made this key for its owner. Absent if the owner made it. |
| `created_by_name` | string | no |  |  |
| `credential` | string | yes |  | Shown in this response only, and never recoverable. |
| `display_name` | string | no |  | The key's owner. On the admin list only. |
| `expired` | boolean | yes |  |  |
| `expires_at` | string (date-time) | no |  |  |
| `id` | string | yes |  |  |
| `last_used_at` | string (date-time) | no |  |  |
| `live` | boolean | yes |  |  |
| `may_mint_keys` | boolean | yes |  | Whether this key may make keys for other accounts. Only the owner, or an instance admin on their own key, switches it on. |
| `may_sign_in` | boolean | yes |  | Whether this key may make a login link for its own account. |
| `minted_by_key` | string | yes |  | The key that made this one, or empty. Revoking that key revokes this one. |
| `name` | string | yes |  |  |
| `revoke_url` | string | yes |  | POST here with the new key, body {}, to revoke it when the job is done. |
| `revoked` | boolean | yes |  |  |
| `revoked_at` | string (date-time) | no |  |  |
| `role` | string | yes | one of `admin`, `user`, `viewer` |  |
| `usage` | string | yes |  |  |
| `user_id` | integer | yes |  |  |

### Aircraft

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `age_seconds` | integer | yes |  |  |
| `altitude_ft` | number or null | yes |  | Above sea level, or null when it reports none. |
| `crossings` | array of [`PathCrossing`](#pathcrossing) | yes |  | Every place the path crosses the edge of one of your switched-on zones, whether or not it would alert. |
| `description` | string | yes |  |  |
| `hex` | string | yes |  |  |
| `icon` | string | yes |  | The class of aircraft it looks like, for drawing it: airliner, fighter, helicopter and so on. unknown when nothing says. |
| `kind` | string | yes |  | What it probably sounds like, such as helicopter or airliner. |
| `lat` | number | yes |  |  |
| `lon` | number | yes |  |  |
| `military` | boolean | yes |  |  |
| `name` | string | yes |  | The callsign, else the registration, else the 24-bit address. |
| `nearest` | [`PathNearest`](#pathnearest) or null | yes |  | Where the path comes closest to where you last said you are, when that is ahead of it and within 5 km. Null otherwise. |
| `on_ground` | boolean | yes |  |  |
| `passes` | array of [`FlyoverPass`](#flyoverpass) | yes |  | Your zones it is predicted to pass, within their warning times and when they alert. |
| `path` | array of object | yes |  | Where it is expected to go in the next 4 minutes, as the corners of a line. Empty when it is on the ground, or does not report enough to tell. |
| `path[].lat` | number | yes |  |  |
| `path[].lon` | number | yes |  |  |
| `plane_alert_ids` | array of string | yes |  | With map_id: which plane alerts on that map this aircraft matches, wherever it is, or near its airport for one about an airport. |
| `rate_fpm` | number | yes |  |  |
| `registration` | string | yes |  |  |
| `skips` | array of [`FlyoverSkip`](#flyoverskip) | yes |  | Your switched-on zones its path crosses without being due an alert, and why. |
| `source` | string | yes |  |  |
| `speed_kt` | number | yes |  |  |
| `track_deg` | number | yes |  |  |
| `type` | string | yes |  |  |

### AircraftSource

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `daily` | integer | yes |  | The most requests in one UTC day, or credits for a source that charges by size. 0 for no limit of ours. |
| `enabled` | boolean | yes |  |  |
| `key_pair` | boolean | yes |  | The key is a client id and secret, written id:secret. |
| `key_set` | boolean | yes |  |  |
| `label` | string | yes |  |  |
| `last_count` | integer | yes |  | Aircraft in the last answer. |
| `last_error` | string | no |  |  |
| `last_ok` | string (date-time) | no |  |  |
| `license` | string | yes |  |  |
| `name` | string | yes |  |  |
| `needs_key` | boolean | yes |  |  |
| `reserve` | boolean | yes |  | Asked only when no other source has answered about a place for 30 seconds. |
| `retry_at` | string (date-time) | no |  |  |
| `takes_key` | boolean | yes |  | A key can be set. Without needs_key it is optional, and allows more. |
| `used_today` | integer | yes |  | Counted for sources with a daily limit. |
| `website` | string | yes |  |  |

### Airport

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `city` | string | yes |  |  |
| `code` | string | yes |  | The three letters on a ticket, else the ICAO code. |
| `lat` | number | yes |  |  |
| `lon` | number | yes |  |  |
| `name` | string | yes |  |  |

### AlertAirport

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `city` | string | yes |  |  |
| `code` | string | yes |  | The three letters on a ticket, else the ICAO or local code. |
| `id` | string | yes |  | What an alert is made with: airport_id in POST /api/plane-alerts (plane_alerts_create over MCP). |
| `lat` | number | yes |  |  |
| `lon` | number | yes |  |  |
| `name` | string | yes |  |  |

### BulkReply

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `done` | integer | yes |  | How many items worked. |
| `failed` | integer | yes |  | How many did not. |
| `results` | array of [`BulkResult`](#bulkresult) | yes |  | One per item, in the order they were sent. |

### BulkResult

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `error` | string | no |  | When it failed: the route's words for why. |
| `index` | integer | yes |  | The item's place in items, from 0. |
| `ok` | boolean | yes |  |  |
| `reply` | object | no |  | When it worked: the route's own reply, if it has one. |
| `request_id` | string | no |  | On a 5xx: the reference that finds this failure in the log. |
| `status` | integer | no |  | When it failed: the status the route would have answered. |

### DataCredit

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `license` | string | yes |  |  |
| `name` | string | yes |  |  |
| `website` | string | yes |  |  |

### Error

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `code` | string | no | one of `not_authenticated`, `not_admin`, `view_only`, `session_only`, `owner_required`, `owner_protected`, `key_minting_off`, `service_account`, `not_found`, `invalid`, `conflict`, `rate_limited`, `forbidden`, `bad_bundle`, `format_unsupported`, `app_mismatch`, `unknown_part`, `too_large`, `maintenance` | On a 4xx: why, for a program to branch on (error is for a person). The list is closed. |
| `error` | string | yes |  |  |
| `field` | string | no |  | On a 400 about one field: its name. |
| `request_id` | string | no |  | On a 5xx: the reference that finds this failure in the log. |

### File

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `chunks` | integer | yes |  |  |
| `created_at` | string (date-time) | yes |  |  |
| `id` | string | yes |  |  |
| `name` | string | yes |  |  |
| `received` | integer | yes |  |  |
| `size` | integer | yes |  |  |
| `state` | string | yes | one of `uploading`, `ready` |  |
| `type` | string | yes |  |  |

### FlyoverAlert

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `altitude_ft` | number | yes |  |  |
| `created_at` | string (date-time) | yes |  |  |
| `description` | string | yes |  |  |
| `distance_m` | number | yes |  |  |
| `event` | string | yes |  | For an alert about an airport, which zone_name then is: landing, takeoff, near or inbound. Else empty. |
| `from_deg` | number | yes |  | The direction it came from, in degrees clockwise from north. |
| `hex` | string | yes |  |  |
| `icon` | string | yes |  | The class of aircraft it looks like, for drawing it: airliner, fighter, helicopter and so on. unknown when nothing says. |
| `id` | string | yes |  |  |
| `lands_at` | string (date-time) | no |  | When it should land at that airport, estimated then. Absent when not known. |
| `loudest_db` | number | yes |  | A rough estimate of how loud it would be at the zone. |
| `military` | boolean | yes |  |  |
| `name` | string | yes |  |  |
| `overhead` | boolean | yes |  |  |
| `pass_at` | string (date-time) | yes |  | When it was predicted to be nearest. |
| `plane_alert_id` | string | yes |  | The plane alert it came from (GET /api/plane-alerts, plane_alerts_list over MCP), empty when a zone sent it. The zone is then the one it was nearest to, and distance_m and altitude_ft are as they were when you were alerted. |
| `plane_alert_name` | string | yes |  |  |
| `quiet` | boolean | yes |  | It fell in the zone's quiet hours, so it was not sent. |
| `recorded` | boolean | yes |  | Its flight was recorded: see GET /api/alerts/{id}/replay. |
| `registration` | string | yes |  |  |
| `type` | string | yes |  |  |
| `zone_id` | string | yes |  |  |
| `zone_name` | string | yes |  |  |

### FlyoverPass

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `altitude_ft` | number | yes |  |  |
| `distance_m` | number | yes |  | How far to the side it passes. 0 is over the zone. |
| `overhead` | boolean | yes |  |  |
| `pass_in_seconds` | integer | yes |  | Until it is nearest. |
| `starts_in_seconds` | integer | yes |  | Until it first counts: crosses the edge, or can be heard. |
| `zone_id` | string | yes |  |  |
| `zone_name` | string | yes |  |  |

### FlyoverSkip

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `altitude_ft` | number | yes |  |  |
| `heard_above_db` | number | yes |  | The least the zone counts as hearable. |
| `lead_minutes` | number | yes |  | The zone's warning time. |
| `loudest_db` | number | yes |  | A rough estimate of how loud it is at most while over the zone. |
| `max_altitude_ft` | number | yes |  | The zone's height limit, 0 for none. |
| `reason` | string | yes | one of `quiet`, `too_high`, `civilian`, `medical`, `hidden_owner`, `filter`, `times`, `turning`, `later` | quiet: estimated too quiet to count. too_high: above the zone's height limit. civilian: the zone is for military aircraft only. medical: it is an air ambulance or a hospital's, and the zone leaves those out. hidden_owner: it is a helicopter registered to a trust, a bank or a leasing company, and the zone takes those for medical ones. filter: the zone's filter leaves this aircraft out. times: the zone does not alert at that time. turning: it is turning and may not come. later: it is further off than the warning time. The last two can still become a pass. |
| `zone_id` | string | yes |  |  |
| `zone_name` | string | yes |  |  |

### HearableArea

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `outline` | array of object | yes |  | The corners, in order, the first not repeated. |
| `outline[].lat` | number | yes |  |  |
| `outline[].lon` | number | yes |  |  |
| `reach_m` | number | yes |  |  |

### IPNames

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `names` | array of object | yes |  |  |
| `names[].created_at` | string (date-time) | yes |  |  |
| `names[].name` | string | yes |  |  |
| `names[].target` | string | yes |  |  |

### Instance

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `accounts` | integer or null | yes |  | Accounts in the instance, its owner seat left out. null when it is not active. |
| `archived_at` | string (date-time) or null | yes |  |  |
| `auth_overrides` | object | yes |  |  |
| `auth_overrides.api_keys_off` | boolean | no |  |  |
| `auth_overrides.invite_links_off` | boolean | no |  |  |
| `auth_overrides.passwords_off` | boolean | no |  |  |
| `created_at` | string (date-time) | yes |  |  |
| `iid` | string | yes |  |  |
| `limits` | object | yes |  |  |
| `limits.max_accounts` | integer | yes | at least 0 | Accounts allowed. 0 uses the server's default. |
| `limits.requests_per_minute` | integer | yes | at least 0 | Requests per minute. 0 uses the server's default. |
| `limits.storage_bytes` | integer | yes | at least 0 | File bytes allowed. 0 uses the server's default. |
| `name` | string | yes |  |  |
| `status` | string | yes |  |  |

### InviteLink

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `created_by` | integer | yes |  |  |
| `created_by_name` | string | no |  |  |
| `expires_at` | string (date-time) | yes |  |  |
| `id` | string | yes |  |  |
| `label` | string | yes |  |  |
| `live` | boolean | yes |  |  |
| `max_uses` | integer | yes |  |  |
| `remaining` | integer | yes |  |  |
| `revoked` | boolean | yes |  |  |
| `role` | string | yes | one of `user`, `viewer` | The role each person who joins gets. |
| `used` | integer | yes |  |  |

### Job

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `interrupted` | boolean | yes |  |  |
| `interval_seconds` | integer | yes |  |  |
| `last_error` | string | no |  |  |
| `last_finished` | string (date-time) | no |  |  |
| `last_note` | string | no |  |  |
| `last_ok` | boolean or null | no |  |  |
| `last_started` | string (date-time) | no |  |  |
| `name` | string | yes |  |  |
| `next_due` | string (date-time) | yes |  |  |
| `running` | boolean | yes |  |  |
| `runs` | integer | yes |  |  |

### Joined

One of these:

1. An object:

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `display_name` | string | yes |  |  |
| `ok` | boolean | yes |  |  |

2. An object:

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `challenge` | string | yes |  |  |
| `two_factor` | boolean | yes |  |  |

### LiveAircraft

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `altitude_ft` | number or null | yes |  | Above sea level, or null when not known. |
| `at` | string (date-time) | yes |  |  |
| `counts` | boolean | yes |  | Whether the zone's rule takes this position for a pass. |
| `db` | number or null | yes |  | A rough estimate of how loud it was at the zone's nearest edge from here. Null when its height, the zone or the rule is not known. |
| `lat` | number | yes |  |  |
| `lon` | number | yes |  |  |
| `reach_m` | number or null | yes |  | How far outside the zone's edge it counts as hearable at this height. hearable has the outline. Null when it is too high to be heard at all, when that does not matter to the zone, long after the pass when it is nowhere near, or when db is null. |
| `source` | string | yes |  |  |
| `speed_kt` | number | yes |  |  |
| `track_deg` | number | yes |  |  |

### LivePosition

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `at` | string (date-time) | yes |  |  |
| `lat` | number | yes |  |  |
| `lon` | number | yes |  |  |

### LogDay

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `date` | string | yes |  |  |
| `entries` | array of object | yes |  |  |
| `next` | integer or null | yes |  |  |

### LogDays

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `days` | array of object | yes |  |  |
| `dropped` | integer | yes |  |  |
| `settings` | object or null | yes |  | config.yaml's logs settings, for the owner only; null for an instance admin. |
| `total_bytes` | integer | yes |  |  |

### LoginLink

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `created_at` | string (date-time) | yes |  |  |
| `expires_at` | string (date-time) or null | yes |  | null when it never expires. |
| `last_used_at` | string (date-time) or null | yes |  |  |
| `max_uses` | integer | yes |  | Sign-ins it allows. 0 when unlimited. |
| `unlimited` | boolean | yes |  |  |
| `uses` | integer | yes |  | Sign-ins so far. |

### Maintenance

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `code` | string | yes | one of `maintenance` |  |
| `error` | string | yes |  |  |
| `maintenance` | string | yes | one of `read_only`, `full` |  |

### MapView

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `east` | number | yes | -180 to 180 |  |
| `north` | number | yes | -90 to 90 |  |
| `south` | number | yes | -90 to 90 |  |
| `west` | number | yes | -180 to 180 |  |

### Me

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `account_role` | string | yes | one of `instance_admin`, `admin`, `user`, `viewer` |  |
| `announcement` | string | yes |  | server.announcement. Empty when there is none. |
| `api_doc_url` | string | yes |  | Where to read the API reference as a page for people: config/api.md in app.repo, or /docs/api when there is no repo. |
| `api_key_id` | string | no |  | API keys only. |
| `api_key_name` | string | no |  | API keys only. |
| `api_keys_enabled` | boolean | yes |  |  |
| `auth` | string | yes |  |  |
| `authenticated` | boolean | yes |  |  |
| `capabilities` | array of string | yes |  | The optional parts of that contract this app has on now: viewer_role, account_expiry, key_minting, invite_links, key_sign_in, service_accounts, key_grants, error_codes, key_rotation, admin_sessions, owner_sign_in, user_theme, instances, instance_admin_sign_in, user_data_copy, view_links, user_data_mirror, account_transfer, account_move. |
| `contract` | integer | yes |  | Which version of the portal contract this app speaks: the Portal contract section of the webserver skills' SKILL.md. |
| `csrf_token` | string | no |  | Browser sessions only. |
| `description` | string | yes |  | app.description. Empty when there is none. |
| `display_name` | string | yes |  |  |
| `files_enabled` | boolean | yes |  | files.enabled: whether the Files screen and routes are on. |
| `has_password` | boolean | yes |  |  |
| `has_pin` | boolean | yes |  |  |
| `id` | integer | yes |  |  |
| `instance` | object or null | no |  | The instance this credential belongs to. Absent in control. |
| `instance.id` | string | yes |  |  |
| `instance.name` | string | no |  | The owner's name for it: for the owner only. |
| `invite_links_enabled` | boolean | yes |  | Whether invite links are on. |
| `is_owner` | boolean | yes |  |  |
| `key` | [`MeKey`](#mekey) | no |  | API keys only: what this key may do. |
| `kind` | string | yes | one of `person`, `service`, `owner` | person, or service for an account that only has API keys and is never signed into (ProjectPortal's own). |
| `login_link` | [`LoginLink`](#loginlink) or null | yes |  | Your own live login link, or null. |
| `logs_enabled` | boolean | yes |  |  |
| `logs_ui_clicks` | boolean | yes |  |  |
| `maintenance` | string | yes | one of `none`, `read_only`, `full` |  |
| `may_mint_keys` | boolean | no |  | API keys only: whether this key may make keys for other accounts. |
| `mcp_doc_url` | string | yes |  | Where to read the MCP tools as a page for people: config/mcp.md in app.repo, or /docs/mcp when there is no repo. |
| `mcp_enabled` | boolean | yes |  | server.mcp: whether POST /mcp answers. |
| `mcp_url` | string | yes |  | Where to read the MCP reference: config/mcp.json in app.repo, or /api/mcp.json when there is no repo. Only with server.mcp on. |
| `openapi_url` | string | yes |  | Where to read this API's reference: config/api.json in app.repo, or /api/api.json when there is no repo. |
| `owner` | boolean | yes |  | Whether this is the owner's account: the same as is_owner, under portal contract v3's name. |
| `password_blocked` | boolean | yes |  |  |
| `passwords_enabled` | boolean | yes |  |  |
| `repo` | string | yes |  | app.repo without a trailing / or .git: where the source lives. Empty when it is not set. |
| `role` | string | yes | one of `instance_admin`, `admin`, `user`, `viewer` | The effective role: never higher than an API key's own. A viewer may read, and change nothing. |
| `scope` | string | yes |  | c for the owner's control session, else the id of the instance this credential belongs to. |
| `shortcuts` | map of string | yes |  | The keyboard shortcuts you changed, by action. Mod is Cmd on a Mac and Ctrl elsewhere. |
| `show_about` | boolean | yes |  | app.show_about: whether the menu has About. |
| `skill` | string | no |  | The webserver skill this app was scaffolded from (go-webserver or python-webserver), from its .skill-origin.yaml. Absent when that is not known. |
| `skill_commit` | string | no |  | The skill's commit this app was scaffolded from or last upgraded to, from its .skill-origin.yaml. Absent when that is not known. |
| `theme_id` | string | yes |  | The theme you use. Empty: the first. |
| `themes` | array of [`Theme`](#theme) or null | yes |  | Your themes (see the Theme schema): your own list, else the app's defaults, else null for the built-in ones. |
| `themes_builtins` | integer | yes |  | Which built-in themes that list has seen (see builtins on POST /api/account/themes). |
| `themes_custom` | boolean | yes |  | Whether you have your own list rather than following the defaults. |
| `two_factor` | boolean | yes |  |  |
| `two_factor_enabled` | boolean | yes |  |  |
| `username` | string | yes |  |  |
| `version` | string | yes |  | The running build. dev when none was stamped. |
| `viewing` | object or null | no |  | Only for a browser opened through a view link: this account is being shown read-only to whoever holds the link. |
| `viewing.label` | string | yes |  |  |
| `viewing.link_id` | string | yes |  |  |
| `viewing.show_banner` | boolean | yes |  |  |
| `webhooks_enabled` | boolean | yes |  | webhooks.enabled: whether webhooks are sent. |

### MeKey

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `expires_at` | string (date-time) | no |  | When the key stops working. Absent when it never does. |
| `id` | string | yes |  |  |
| `may_mint_keys` | boolean | yes |  | Whether this key may make keys for other accounts. |
| `may_sign_in` | boolean | yes |  | Whether this key may make a login link for its own account. |
| `name` | string | yes |  |  |
| `role` | string | yes | one of `admin`, `user`, `viewer` | The key's own role. The role it acts with is the lower of this and the account's. |

### Member

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `display_name` | string | yes |  |  |
| `id` | integer | yes |  |  |

### Mirror

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `created_at` | string (date-time) | yes |  |  |
| `created_by` | integer | yes |  |  |
| `from_user_id` | integer | yes |  |  |
| `id` | integer | yes |  |  |
| `last_error` | string | yes |  |  |
| `last_report` | array of [`MirrorPart`](#mirrorpart) | yes |  |  |
| `last_sync_at` | string (date-time) or null | yes |  |  |
| `not_mirrored` | array of [`UserDataNotCopied`](#userdatanotcopied) | yes |  |  |
| `on_name_clash` | string | yes |  |  |
| `to_user_id` | integer | yes |  |  |
| `two_way` | boolean | yes |  |  |

### MirrorPart

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `conflicts` | integer | yes |  | Two-way: records changed on both sides; the later change won. |
| `copied` | integer | yes |  | New records copied to the other side. |
| `deleted` | integer | yes |  | Copies deleted because their record was. |
| `name` | string | yes |  |  |
| `skipped` | integer | yes |  | Records left out: a name clash under skip, or one the part could not copy now. |
| `updated` | integer | yes |  | Copies brought up to date. |

### NewAPIKey

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `agent_key` | boolean | yes |  | A short-lived key another key made for itself (POST /api/keys/self/mint), usually an agent on MCP. |
| `created_at` | string (date-time) | yes |  |  |
| `created_by` | integer | no |  | The admin who made this key for its owner. Absent if the owner made it. |
| `created_by_name` | string | no |  |  |
| `credential` | string | yes |  | Shown in this response only, and never recoverable. |
| `display_name` | string | no |  | The key's owner. On the admin list only. |
| `expired` | boolean | yes |  |  |
| `expires_at` | string (date-time) | no |  |  |
| `id` | string | yes |  |  |
| `last_used_at` | string (date-time) | no |  |  |
| `live` | boolean | yes |  |  |
| `may_mint_keys` | boolean | yes |  | Whether this key may make keys for other accounts. Only the owner, or an instance admin on their own key, switches it on. |
| `may_sign_in` | boolean | yes |  | Whether this key may make a login link for its own account. |
| `minted_by_key` | string | yes |  | The key that made this one, or empty. Revoking that key revokes this one. |
| `name` | string | yes |  |  |
| `revoked` | boolean | yes |  |  |
| `revoked_at` | string (date-time) | no |  |  |
| `role` | string | yes | one of `admin`, `user`, `viewer` |  |
| `user_id` | integer | yes |  |  |

### NotificationOutcome

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `channel` | string | yes | one of `push`, `pushover`, `ipb` |  |
| `ok` | boolean | yes |  |  |
| `reason` | string | no |  | Why it failed. |

### OverheadComing

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `altitude_ft` | number | yes |  | Its height above sea level as it passes. |
| `counts` | boolean | yes |  | The zone is due to alert about it, or has. |
| `description` | string | yes |  |  |
| `distance_m` | number | yes |  | How far to the side it will pass. |
| `from_deg` | number | yes |  | The direction it comes from, in degrees clockwise from north. |
| `hex` | string | yes |  |  |
| `kind` | string | yes |  | What it probably sounds like, such as helicopter or airliner. |
| `loudest_db` | number | yes |  | A rough estimate of how loud it will be there. |
| `military` | boolean | yes |  |  |
| `name` | string | yes |  | The callsign, else the registration, else the 24-bit address. |
| `over` | boolean | yes |  | It will go over the zone itself. |
| `pass_in_seconds` | integer | yes |  | Until it is nearest. |
| `reason` | string | yes | one of ``, `quiet`, `too_high`, `civilian`, `medical`, `hidden_owner`, `filter`, `times`, `turning`, `later` | Why it crosses the zone without counting, as in skips of GET /api/aircraft (aircraft_list over MCP). Empty when it counts. |
| `registration` | string | yes |  |  |
| `starts_in_seconds` | integer | yes |  | Until it can be heard there, or crosses the edge. |
| `type` | string | yes |  |  |

### OverheadNow

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `age_seconds` | integer | yes |  | How old its last report is. Where it is now is worked out from that. |
| `altitude_ft` | number or null | yes |  | Above sea level, or null when it reports none. |
| `bearing_deg` | number | yes |  | Where to look for it from the middle of the zone, in degrees clockwise from north. |
| `counts` | boolean | yes |  | It is what the zone alerts about: loud enough to hear there, or over it, whichever the zone is for, and one its filter lets through. |
| `db` | number or null | yes |  | A rough estimate of how loud it is at the zone now. Null without an altitude. |
| `description` | string | yes |  |  |
| `distance_m` | number | yes |  | How far to the side of the zone it is. 0 is over it. |
| `hex` | string | yes |  |  |
| `kind` | string | yes |  | What it probably sounds like, such as helicopter or airliner. |
| `military` | boolean | yes |  |  |
| `name` | string | yes |  | The callsign, else the registration, else the 24-bit address. |
| `over` | boolean | yes |  | It is over the zone itself. |
| `registration` | string | yes |  |  |
| `speed_kt` | number | yes |  |  |
| `track_deg` | number | yes |  | Which way it is flying. |
| `type` | string | yes |  |  |

### OverheadZone

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `coming` | array of [`OverheadComing`](#overheadcoming) | yes |  | Soonest first. None of these are in now. |
| `now` | array of [`OverheadNow`](#overheadnow) | yes |  | Nearest first. |
| `status` | string | yes | one of `watching`, `not_watching`, `no_position`, `off` | watching: nothing listed means nothing is there. For the others aircraft may be missing. not_watching: no source has answered about it lately. no_position: it goes where you go, and where that is is not known. off: the zone is switched off. |
| `zone_id` | string | yes |  |  |
| `zone_name` | string | yes |  |  |

### PastPass

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `alert_id` | string | yes |  | The alert the zone made about it, empty for none. See GET /api/alerts/{id}/replay (alert_replay over MCP) and GET /api/alerts/{id}/live (alert_live over MCP). |
| `altitude_ft` | number | yes |  | Its height above sea level as it passed. |
| `at` | string (date-time) | yes |  | When it was nearest. |
| `counts` | boolean | yes |  | It was what the zone alerts about, by the zone's settings now: loud enough to hear there, or over it, whichever the zone is for. |
| `db` | number | yes |  | A rough estimate of how loud it was there. |
| `description` | string | yes |  |  |
| `distance_m` | number | yes |  | How far to the side of the zone it passed. 0 is over it. |
| `hex` | string | yes |  |  |
| `kind` | string | yes |  | What it probably sounds like, such as helicopter or airliner. |
| `military` | boolean | yes |  |  |
| `name` | string | yes |  | The callsign, else the registration, else the 24-bit address. |
| `over` | boolean | yes |  | It went over the zone itself. |
| `registration` | string | yes |  |  |
| `seconds_ago` | integer | yes |  |  |
| `track_deg` | number or null | yes |  | Which way it was flying, or null when not known. |
| `type` | string | yes |  |  |
| `zone_id` | string | yes |  |  |
| `zone_name` | string | yes |  |  |

### PastSearch

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `places` | array of [`Place`](#place) | yes |  |  |
| `query` | string | yes |  |  |
| `used_at` | string (date-time) | yes |  |  |

### PathCrossing

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `altitude_ft` | number | yes |  |  |
| `entering` | boolean | yes |  | True going into the zone, false coming out. |
| `in_seconds` | integer | yes |  |  |
| `lat` | number | yes |  |  |
| `lon` | number | yes |  |  |
| `zone_id` | string | yes |  |  |
| `zone_name` | string | yes |  |  |

### PathNearest

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `altitude_ft` | number | yes |  |  |
| `distance_m` | number | yes |  |  |
| `in_seconds` | integer | yes |  |  |
| `lat` | number | yes |  |  |
| `lon` | number | yes |  |  |

### Place

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `center` | object | yes |  |  |
| `center.lat` | number | yes |  |  |
| `center.lon` | number | yes |  |  |
| `label` | string | yes |  | The full name, with the region and country it is in. |
| `name` | string | yes |  |  |
| `view` | object | yes |  | The part of the map that shows it, in degrees. East can be past 180, or west below -180. |
| `view.east` | number | yes |  |  |
| `view.north` | number | yes |  |  |
| `view.south` | number | yes |  |  |
| `view.west` | number | yes |  |  |

### PlaceProvider

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `chosen` | boolean | yes |  | You search with this one. Always false in the admin and owner lists. |
| `daily` | integer | yes |  | The most of those in one UTC day. 0 for no limit of ours. |
| `daily_suggest` | integer | yes |  |  |
| `daily_tiles` | integer | yes |  |  |
| `enabled` | boolean | yes |  | False when the server's owner switched it off for everyone. |
| `key_from` | string | yes | one of `you`, `instance`, `server`, `none` | Whose key is used: yours, else your instance's, else the server's. |
| `key_set` | boolean | yes |  | The key this list is about is saved: yours, your instance's in the admin list, or the server's in the owner's. |
| `label` | string | yes |  |  |
| `name` | string | yes |  |  |
| `needs_key` | boolean | yes |  |  |
| `suggests` | boolean | yes |  | It suggests places while you type. The others answer only a finished search. |
| `used` | integer | yes |  | Searches with the key this UTC day. |
| `used_suggest` | integer | yes |  | Suggestions asked for while typing, when they are counted on their own. |
| `used_tiles` | integer | yes |  | Pieces of the provider's own map, counted 50 at a time. |
| `website` | string | yes |  |  |

### PlaceSuggestion

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `center` | object or null | no |  |  |
| `center.lat` | number | yes |  |  |
| `center.lon` | number | yes |  |  |
| `id` | string | no |  | Send it to POST /api/places/resolve to learn where this is. Empty when center says it. |
| `label` | string | yes |  |  |
| `name` | string | yes |  |  |
| `view` | object or null | no |  |  |
| `view.east` | number | yes |  |  |
| `view.north` | number | yes |  |  |
| `view.south` | number | yes |  |  |
| `view.west` | number | yes |  |  |

### PlaneAlert

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `airport` | [`AlertAirport`](#alertairport) or null | yes |  | The airport it is about in place of any zone, else null. |
| `callsigns` | array of string | yes |  |  |
| `classes` | array of string | yes |  |  |
| `created_at` | string (date-time) | yes |  |  |
| `distance_m` | number | yes |  |  |
| `enabled` | boolean | yes |  |  |
| `events` | array of string | yes |  | What it tells about at the airport: landing, takeoff, near and inbound. |
| `id` | string | yes |  |  |
| `in_reach` | integer | yes |  | How many aircraft match and are near enough right now, as far as they have been looked for. One that is switched off is not looked for. |
| `ipb` | boolean | yes |  |  |
| `military_only` | boolean | yes |  |  |
| `name` | string | yes |  |  |
| `names` | array of string | yes |  | The first few of those, nearest first. |
| `no_place` | boolean | yes |  | True when there is nowhere to measure from: its zone is gone, no zone is switched on, or the zone follows you and does not know where you are. It tells about nothing until then. |
| `push` | boolean | yes |  |  |
| `pushover` | boolean | yes |  |  |
| `quiet_from` | string | yes |  |  |
| `quiet_to` | string | yes |  |  |
| `registrations` | array of string | yes |  |  |
| `sound` | string | yes |  |  |
| `time_zone` | string | yes |  |  |
| `types` | array of string | yes |  |  |
| `urgency` | string | yes | one of `quiet`, `normal`, `high`, `emergency` |  |
| `zone_id` | string | yes |  | Empty for any zone that is switched on. |

### PortalAccount

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `display_name` | string | yes |  |  |
| `id` | integer | yes |  |  |
| `keys` | array of [`APIKey`](#apikey) | yes |  | Its live keys, newest first. |
| `signs_in_owner` | boolean | yes |  | Whether it may sign you, the owner, in (owner_sign_in). |

### PruneResult

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `bytes_after` | integer | yes |  |  |
| `bytes_before` | integer | yes |  |  |
| `compressed` | integer | yes |  |  |
| `deleted` | integer | yes |  |  |

### PushDevice

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `created_at` | string (date-time) | yes |  |  |
| `id` | string | yes |  |  |
| `user_agent` | string | yes |  |  |

### PushoverSound

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `custom` | boolean | yes |  | Uploaded at pushover.net, by whoever the app token belongs to. |
| `id` | string | yes |  | What a zone's sound is set to. |
| `name` | string | yes |  |  |

### RegularFlight

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `chance` | number | yes |  | How likely it is to come that day, 0 to 1, from how often it has, with recent weeks and the same weekday counting for more. |
| `description` | string | yes |  |  |
| `early_minute` | integer | yes |  | Most visits are between this and late_minute, which is the smaller when they cross midnight. |
| `icon` | string | yes |  | The class of aircraft it looks like, for drawing it. |
| `late_minute` | integer | yes |  |  |
| `military` | boolean | yes |  |  |
| `name` | string | yes |  | The callsign, or the registration of an aircraft that sends none. |
| `next_at` | string (date-time) | yes |  | When it is expected next. |
| `seen_days` | integer | yes |  | On how many days it came at about this time. |
| `type` | string | yes |  |  |
| `usual_minute` | integer | yes |  | When it usually comes, in minutes after midnight in time_zone. |
| `watched_days` | integer | yes |  | On how many days the zone was watched at that time, since it first came. |

### ReplayFix

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `altitude_ft` | number or null | yes |  | Above sea level, or null when not known. |
| `at` | string (date-time) | yes |  |  |
| `counts` | boolean | yes |  | Whether the zone's rule takes this position for a pass. |
| `db` | number or null | yes |  | A rough estimate of how loud it was at the zone's nearest edge from here. Null when its height, the zone or the rule is not known. |
| `lat` | number | yes |  |  |
| `lon` | number | yes |  |  |
| `reach_m` | number or null | yes |  | How far outside the zone's edge it counts as hearable at this height. hearable has the outline. Null when it is too high to be heard at all, when that does not matter to the zone, long after the pass when it is nowhere near, or when db is null. |

### ReplayNearest

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `altitude_ft` | number or null | yes |  | Above sea level, or null when not known. |
| `at` | string (date-time) | yes |  |  |
| `counts` | boolean | yes |  | Whether the zone's rule takes this position for a pass. |
| `db` | number or null | yes |  | A rough estimate of how loud it was at the zone's nearest edge from here. Null when its height, the zone or the rule is not known. |
| `distance_m` | number | yes |  | From the zone's edge. 0 is over the zone. |
| `lat` | number | yes |  |  |
| `lon` | number | yes |  |  |
| `reach_m` | number or null | yes |  | How far outside the zone's edge it counts as hearable at this height. hearable has the outline. Null when it is too high to be heard at all, when that does not matter to the zone, long after the pass when it is nowhere near, or when db is null. |

### ReplayRule

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `elevation_ft` | number | yes |  | The ground's height that was used, 0 for a zone that follows you. |
| `heard_above_db` | number | yes |  | The least estimated level at the zone's edge that counts as hearable. Not used by overhead. |
| `ignore_height` | boolean | yes |  | Its height was left out when judging whether it was loud enough. db still has it. |
| `kind` | string | yes |  | What the aircraft was taken to sound like, such as helicopter or airliner. |
| `max_altitude_ft` | number | yes |  |  |
| `mode` | string | yes | one of `hearing`, `overhead`, `military` |  |
| `overhead_counts` | boolean | yes |  | Crossing the zone was enough for this aircraft, however quiet: it is military, and the zone's military_overhead is on. |
| `saved` | boolean | yes |  | True when this is the rule as it was when you were alerted. False when that was not kept, and it is worked out from the zone's settings now. |

### ReplayZone

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `center` | object | yes |  |  |
| `center.lat` | number | yes |  |  |
| `center.lon` | number | yes |  |  |
| `points` | array of object | yes |  |  |
| `points[].lat` | number | yes |  |  |
| `points[].lon` | number | yes |  |  |
| `radius_m` | number | yes |  |  |
| `shape` | string | yes |  |  |

### Revoked

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `api_keys` | integer | yes |  |  |
| `login_links` | integer | yes |  |  |
| `passwords` | integer | yes |  |  |
| `sessions` | integer | yes |  |  |

### RotatedKey

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `credential` | string | yes |  | The key's new credential, shown in this response only. The old one stopped working. |

### SavedMap

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `access` | string | yes | one of `private`, `signed_in`, `anyone` | Who can open it besides you, and never change it: nobody, anyone signed in on this server, or anyone with its address. |
| `created_at` | string (date-time) | yes |  |  |
| `ending` | string | yes |  | The end of its address. |
| `id` | string | yes |  |  |
| `name` | string | yes |  |  |
| `path` | string | yes |  | Its address on this server. |
| `plane_alert_ids` | array of string | yes |  |  |
| `view` | [`MapView`](#mapview) | yes |  |  |
| `zone_ids` | array of string | yes |  |  |

### Session

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `created_at` | string (date-time) | yes |  |  |
| `current` | boolean | yes |  |  |
| `expires_at` | string (date-time) | yes |  |  |
| `id` | string | yes |  |  |
| `ip` | string | no |  |  |
| `ip_name` | string | no |  | What the owner calls this address on the Logs screen. The owner's own list only. |
| `label` | string | no |  | The name you gave this device. |
| `last_seen_at` | string (date-time) | no |  |  |
| `user_agent` | string | no |  |  |

### SettingsResult

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `applied` | array of string or null | yes |  |  |
| `changes` | array of object or null | yes |  |  |
| `restart` | array of string or null | yes |  |  |
| `scripts` | array of string or null | yes |  |  |
| `unchanged` | array of string or null | yes |  |  |
| `version` | string | yes |  |  |

### SettingsSnapshot

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `error` | object or null | yes |  |  |
| `error.at` | string (date-time) | yes |  |  |
| `error.message` | string | yes |  |  |
| `error.origin` | string | yes |  |  |
| `file` | string | yes |  |  |
| `in_container` | boolean | yes |  |  |
| `secret_file` | string | yes |  |  |
| `sections` | array of object | yes |  |  |
| `sections[].help` | string | yes |  |  |
| `sections[].keys` | array of object | yes |  |  |
| `sections[].keys[].apply` | string | yes |  |  |
| `sections[].keys[].default` | any | yes |  |  |
| `sections[].keys[].file_only` | boolean | yes |  | A path: change it in config.yaml, never here. |
| `sections[].keys[].help` | string | yes |  |  |
| `sections[].keys[].in_file` | boolean | yes |  |  |
| `sections[].keys[].key` | string | yes |  |  |
| `sections[].keys[].locked` | boolean | yes |  |  |
| `sections[].keys[].name` | string | yes |  |  |
| `sections[].keys[].pending_restart` | boolean | yes |  |  |
| `sections[].keys[].running` | any | yes |  |  |
| `sections[].keys[].type` | string | yes |  |  |
| `sections[].keys[].value` | any | yes |  |  |
| `sections[].name` | string | yes |  |  |
| `stale` | boolean | yes |  |  |
| `version` | string | yes |  | Send it back when saving: a changed file is refused with a 409. |
| `writable` | boolean | yes |  |  |

### SharedAircraft

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `age_seconds` | integer | yes |  |  |
| `altitude_ft` | number or null | yes |  |  |
| `chosen` | boolean | yes |  | True for one the map picks out. |
| `crossings` | array of [`SharedCrossing`](#sharedcrossing) | yes |  |  |
| `description` | string | yes |  |  |
| `hex` | string | yes |  |  |
| `icon` | string | yes |  |  |
| `kind` | string | yes |  |  |
| `lat` | number | yes |  |  |
| `lon` | number | yes |  |  |
| `military` | boolean | yes |  |  |
| `name` | string | yes |  |  |
| `on_ground` | boolean | yes |  |  |
| `passes` | array of [`SharedPass`](#sharedpass) | yes |  | The map's zones it is predicted to pass. |
| `path` | array of object | yes |  |  |
| `path[].lat` | number | yes |  |  |
| `path[].lon` | number | yes |  |  |
| `rate_fpm` | number | yes |  |  |
| `registration` | string | yes |  |  |
| `speed_kt` | number | yes |  |  |
| `track_deg` | number | yes |  |  |
| `type` | string | yes |  |  |

### SharedCrossing

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `altitude_ft` | number | yes |  |  |
| `entering` | boolean | yes |  |  |
| `in_seconds` | integer | yes |  |  |
| `lat` | number | yes |  |  |
| `lon` | number | yes |  |  |
| `zone_id` | string | yes |  |  |
| `zone_name` | string | yes |  |  |

### SharedPass

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `altitude_ft` | number | yes |  |  |
| `distance_m` | number | yes |  |  |
| `overhead` | boolean | yes |  |  |
| `pass_in_seconds` | integer | yes |  |  |
| `starts_in_seconds` | integer | yes |  |  |
| `zone_id` | string | yes |  |  |
| `zone_name` | string | yes |  |  |

### SharedZone

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `center` | object | yes |  |  |
| `center.lat` | number | yes |  |  |
| `center.lon` | number | yes |  |  |
| `id` | string | yes |  | Its place in this list, and nothing else. |
| `name` | string | yes |  |  |
| `points` | array of object | yes |  |  |
| `points[].lat` | number | yes |  |  |
| `points[].lon` | number | yes |  |  |
| `radius_m` | number | yes |  |  |
| `shape` | string | yes | one of `circle`, `polygon` |  |

### SignIn

One of these:

1. An object:

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ok` | boolean | yes |  |  |

2. An object:

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `challenge` | string | yes |  |  |
| `two_factor` | boolean | yes |  |  |

### SourceKey

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `chosen` | boolean | yes |  | You want this source asked about your places. Always true in the admin list. |
| `daily` | integer | yes |  | The most requests in one UTC day with one key, or credits for a source that charges by size. 0 for no limit of ours. |
| `enabled` | boolean | yes |  | False when the server's owner switched the source off for everyone. No key is used then. |
| `key_from` | string | yes | one of `you`, `instance`, `server`, `none` | Whose key is used: yours, else your instance's, else the server's. |
| `key_pair` | boolean | yes |  | The key is a client id and secret, written id:secret. |
| `key_set` | boolean | yes |  | The key this list is about is saved: yours, or your instance's in the admin list. |
| `label` | string | yes |  |  |
| `last_count` | integer | yes |  | Aircraft in the last answer. |
| `last_error` | string | no |  |  |
| `last_ok` | string (date-time) | no |  |  |
| `name` | string | yes |  |  |
| `needs_key` | boolean | yes |  | False when the source is asked without a key too, and a key only allows more. |
| `reserve` | boolean | yes |  | Asked only when no other source has answered about a place for 30 seconds. |
| `retry_at` | string (date-time) | no |  |  |
| `takes_key` | boolean | yes |  | False when no key can be set for it. |
| `used_today` | integer | yes |  | Counted for sources with a daily limit. |
| `website` | string | yes |  |  |

### Theme

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `accent` | string | yes |  | The main color: what you can press. |
| `background` | string | no |  | The page. Left out: the mode's own. |
| `button` | object or null | no |  | How the theme's buttons look. A choice left out is the default (rounded, normal, raised, normal). |
| `button.case` | string | no | one of `normal`, `upper` |  |
| `button.depth` | string | no | one of `flat`, `raised`, `glossy` |  |
| `button.shape` | string | no | one of `square`, `soft`, `rounded`, `pill` |  |
| `button.weight` | string | no | one of `normal`, `medium`, `bold` |  |
| `dark` | object or null | no |  | A light theme's colors for dark mode, kept while it is light. Switching the theme to dark swaps them in. A light theme's light (or a dark theme's dark) is dropped. |
| `dark.accent` | string | yes |  | The main color: what you can press. |
| `dark.background` | string | no |  | The page. Left out: the mode's own. |
| `dark.overrides` | map of string | no |  | Worked-out colors replaced by name: text, accent, accentFg, accentText, second, secondFg, secondText, link, navLink, background, surface, nested, chrome, bar (the bar across the top), barText, info, infoBorder, border, rowOdd and rowEven (alternating table rows), and for each button variant V (Secondary, Success, Danger, Warning, Info, Light, Dark) btnV, btnVFg and btnVText. Leaving one out puts the readable color back. |
| `dark.second` | string | yes |  | Says where you are: active nav item, headings, info. |
| `dark.surface` | string | no |  | Cards. Left out: the mode's own. |
| `id` | string | yes |  | Lower-case letters, digits, - and _, up to 32. |
| `light` | object or null | no |  | A dark theme's colors for light mode, kept while it is dark. Switching the theme to light swaps them in. |
| `light.accent` | string | yes |  | The main color: what you can press. |
| `light.background` | string | no |  | The page. Left out: the mode's own. |
| `light.overrides` | map of string | no |  | Worked-out colors replaced by name: text, accent, accentFg, accentText, second, secondFg, secondText, link, navLink, background, surface, nested, chrome, bar (the bar across the top), barText, info, infoBorder, border, rowOdd and rowEven (alternating table rows), and for each button variant V (Secondary, Success, Danger, Warning, Info, Light, Dark) btnV, btnVFg and btnVText. Leaving one out puts the readable color back. |
| `light.second` | string | yes |  | Says where you are: active nav item, headings, info. |
| `light.surface` | string | no |  | Cards. Left out: the mode's own. |
| `mode` | string | yes | one of `light`, `dark` |  |
| `name` | string | yes |  | 1 to 60 characters. |
| `overrides` | map of string | no |  | Worked-out colors replaced by name: text, accent, accentFg, accentText, second, secondFg, secondText, link, navLink, background, surface, nested, chrome, bar (the bar across the top), barText, info, infoBorder, border, rowOdd and rowEven (alternating table rows), and for each button variant V (Secondary, Success, Danger, Warning, Info, Light, Dark) btnV, btnVFg and btnVText. Leaving one out puts the readable color back. |
| `second` | string | yes |  | Says where you are: active nav item, headings, info. |
| `surface` | string | no |  | Cards. Left out: the mode's own. |

### TrafficCount

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `count` | integer | yes |  |  |
| `description` | string | yes |  | The aircraft's long name, as it was on the latest visit. |
| `icon` | string | yes |  | The class of aircraft it looks like, for drawing it. |
| `last_at` | string (date-time) | yes |  |  |
| `name` | string | yes |  |  |
| `type` | string | yes |  |  |

### TrafficDirection

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `count` | integer | yes |  |  |
| `direction` | string | yes | one of `n`, `ne`, `e`, `se`, `s`, `sw`, `w`, `nw` |  |

### TrafficSlot

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `hour` | integer | yes |  |  |
| `per_hour` | number or null | yes |  | Aircraft in each hour watched, or null when this time has been watched for less than half an hour. |
| `visits` | integer | yes |  |  |
| `watched_hours` | number | yes |  |  |

### TrafficWeekday

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `hours` | array of [`TrafficSlot`](#trafficslot) | yes |  |  |
| `weekday` | integer | yes |  | 0 is Sunday. |

### TransferPart

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `clashes` | array of string | yes |  | The bundle's names the account already had, at most 50; the counts cover the rest. |
| `imported` | integer | yes |  | Records imported as new ones. |
| `merged` | integer | yes |  | Records whose items went into the account's record of the same name (on_name_clash merge). |
| `name` | string | yes |  | The part: a kind of record, as the app registered it. |
| `skipped` | integer | yes |  | Records not imported: a name clash under skip, what the account already had of its own, or a file whose bytes the bundle does not hold. |

### User

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `created_at` | string (date-time) | yes |  |  |
| `disabled` | boolean | yes |  | Switched off, or its expiry has passed. |
| `display_name` | string | yes |  |  |
| `expired` | boolean | yes |  | Whether expires_at has passed. |
| `expires_at` | string (date-time) or null | yes |  | When the account stops working, or null for never. |
| `has_password` | boolean | yes |  |  |
| `id` | integer | yes |  |  |
| `kind` | string | yes | one of `person`, `service`, `owner` | person; service for an account with API keys only (ProjectPortal's own); owner for the owner's own account in an instance. |
| `login_link` | [`LoginLink`](#loginlink) or null | yes |  | The account's live login link, or null. |
| `owner` | boolean | yes |  |  |
| `password_blocked` | boolean | yes |  |  |
| `role` | string | yes | one of `instance_admin`, `admin`, `user`, `viewer` |  |
| `two_factor` | boolean | yes |  |  |
| `username` | string | yes |  | Empty until a password is set. |

### UserDataNotCopied

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `name` | string | yes |  |  |
| `reason` | string | yes |  |  |

### UserDataPart

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `clashes` | array of string | yes |  | The source's names the target already had, at most 50; the counts cover the rest. |
| `copied` | integer | yes |  | Records copied as new ones. |
| `merged` | integer | yes |  | Records whose items went into the target's record of the same name (on_name_clash merge). |
| `name` | string | yes |  | The part: a kind of record, as the app registered it. |
| `skipped` | integer | yes |  | Records not copied: a name clash under skip, or what the target already had of its own. |

### ViewLink

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `auto_open` | boolean | yes |  | Whether the view opens without the visitor pressing Open view. |
| `created_at` | string (date-time) | yes |  |  |
| `created_by` | integer | yes |  | Who made it: the account itself, or an admin. |
| `expires_at` | string (date-time) or null | yes |  | null when it never expires. |
| `id` | string | yes |  |  |
| `label` | string | yes |  |  |
| `last_used_at` | string (date-time) or null | yes |  |  |
| `live` | boolean | yes |  | Whether it still opens the account: not revoked, expired or used up. |
| `max_uses` | integer | yes |  | Visits it allows. 0 when unlimited. |
| `revoked_at` | string (date-time) or null | yes |  |  |
| `show_banner` | boolean | yes |  | Whether the visitor sees a banner saying this is a read-only view. |
| `user_id` | integer | yes |  |  |
| `uses` | integer | yes |  | Visits so far. |

### Webhook

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `created_at` | string (date-time) | yes |  |  |
| `enabled` | boolean | yes |  |  |
| `events` | array of string | yes |  |  |
| `id` | string | yes |  |  |
| `name` | string | yes |  |  |
| `url` | string | yes |  |  |

### WebhookDelivery

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `attempts` | integer | yes |  |  |
| `created_at` | string (date-time) | yes |  |  |
| `event` | string | yes |  |  |
| `finished_at` | string (date-time) | no |  |  |
| `id` | string | yes |  |  |
| `last_error` | string | no |  |  |
| `last_status` | integer | no |  |  |
| `next_attempt_at` | string (date-time) | yes |  |  |
| `status` | string | yes |  |  |

### Zone

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `alert_when` | string | yes | one of `any`, `times`, `started`, `there` | When it alerts: any for any time, times for only in windows, started for only while it is being watched, there for only while you are there. |
| `arrived_at` | string (date-time) or null | yes |  | For there: since when you have been there, or null when you are not. |
| `center` | object | yes |  |  |
| `center.lat` | number | yes |  |  |
| `center.lon` | number | yes |  |  |
| `created_at` | string (date-time) | yes |  |  |
| `device_id` | string | yes |  | The one device a follow zone goes around, empty when it goes around whichever said last where it is. |
| `device_name` | string | yes |  |  |
| `elevation_ft` | number | yes |  |  |
| `enabled` | boolean | yes |  |  |
| `filter` | [`ZoneFilter`](#zonefilter) | yes |  | Which aircraft it alerts about: those that match any one entry of any field. All of them when every field is empty. Then, with skip_medical, air ambulances and hospital aircraft are left out, and with skip_hidden_owner too, helicopters whose registered owner does not say who flies them. |
| `heard_above_db` | number | yes |  | The least estimated level that counts as hearable, in dB. |
| `id` | string | yes |  |  |
| `ignore_height` | boolean | yes |  | Whether an aircraft's height is left out when judging how loud it is. |
| `ipb` | boolean | yes |  |  |
| `lead_minutes` | number | yes |  |  |
| `max_altitude_ft` | number | yes |  |  |
| `military_overhead` | boolean | yes |  | Whether a military aircraft that crosses the zone counts however high or quiet it is. |
| `mode` | string | yes | one of `hearing`, `overhead`, `military` |  |
| `name` | string | yes |  |  |
| `paused_by` | string | yes |  | For a follow zone: the id of the zone you are at, which alerts in its place. Empty when it is not paused. |
| `points` | array of object | yes |  |  |
| `points[].lat` | number | yes |  |  |
| `points[].lon` | number | yes |  |  |
| `position` | [`LivePosition`](#liveposition) or null | yes |  | Where a follow zone is now, or null when that is not known or it does not follow. |
| `push` | boolean | yes |  |  |
| `pushover` | boolean | yes |  |  |
| `quiet_from` | string | yes |  |  |
| `quiet_to` | string | yes |  |  |
| `radius_m` | number | yes |  |  |
| `sensitivity` | integer | yes |  | The round number from 1 to 5 nearest to heard_above_db. |
| `shape` | string | yes | one of `circle`, `polygon`, `follow` |  |
| `sound` | string | yes |  | What Pushover plays, empty for your usual one. |
| `steady_anyway_seconds` | integer | yes |  | For steady_only: an aircraft this many seconds away or less counts while still turning. 0 is never. |
| `steady_only` | boolean | yes |  | Whether an aircraft that is turning has to straighten toward the zone, or be coming however the turn ends, before it counts. |
| `steady_turn_seconds` | integer | yes |  | For steady_only: how many more seconds the turn might go on. |
| `switch_at` | string (date-time) or null | yes |  | When it next switches itself off, or on when it is off. Null for never. |
| `switch_minutes` | integer | yes |  | How long it was last switched on or off for, to offer again. |
| `there_distance_m` | number | yes |  |  |
| `there_keep_gps` | boolean | yes |  | Whether your follow zones stay on while you are there. |
| `there_on` | string | yes | one of `enter`, `arrive` | For there: whether crossing into it counts, or only staying near its middle. |
| `there_seconds` | integer | yes |  |  |
| `time_zone` | string | yes |  |  |
| `urgency` | string | yes | one of `quiet`, `normal`, `high`, `emergency` |  |
| `waiting` | boolean | yes |  | True for a follow zone with no position from the last 10 minutes: it is watching nothing. |
| `watch_minutes` | integer | yes |  |  |
| `watch_until` | string (date-time) or null | yes |  | When the watch of this zone that is running ends, or null for none. |
| `windows` | array of object | yes |  |  |
| `windows[].days` | array of integer | yes |  | The days it starts on: 0 is Sunday, 6 Saturday. |
| `windows[].from` | string | yes |  | HH:MM. |
| `windows[].to` | string | yes |  | HH:MM. When it is not after from, it is the next day's. |

### ZoneAnalysis

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `aircraft` | integer | yes |  | How many different aircraft. |
| `busiest_hour` | integer or null | yes |  | The hour of the day with the most aircraft for the time watched, 0-23, or null when not known. |
| `directions` | array of [`TrafficDirection`](#trafficdirection) | yes |  | Which way they were flying. |
| `flights` | array of [`TrafficCount`](#trafficcount) | yes |  | The most seen callsigns, up to 10. |
| `hours` | array of [`TrafficSlot`](#trafficslot) | yes |  |  |
| `median_altitude_ft` | number | yes |  | Half of them were higher than this as they passed. 0 without visits. |
| `military` | integer | yes |  |  |
| `overhead` | integer | yes |  | How many of the visits crossed the zone itself. |
| `per_day` | number | yes |  | Visits in 24 hours of watching. |
| `registrations` | array of [`TrafficCount`](#trafficcount) | yes |  | The most seen single aircraft, up to 10. |
| `regulars` | array of [`RegularFlight`](#regularflight) | yes |  | Flights that came at about the same time on 3 days or more and are expected again, soonest first, up to 100. |
| `regulars_total` | integer | yes |  |  |
| `since` | string (date-time) or null | yes |  | The first hour watched in the days asked for, or null when there is none yet. |
| `types` | array of [`TrafficCount`](#trafficcount) | yes |  | The most seen, up to 10. |
| `visits` | integer | yes |  | Aircraft that came close enough. One that stays near, or comes back within 10 minutes, is one visit. |
| `watched_days` | integer | yes |  | On how many days it was watched at all. |
| `watched_hours` | number | yes |  |  |
| `week` | array of [`TrafficWeekday`](#trafficweekday) | yes |  |  |
| `zone_id` | string | yes |  |  |

### ZoneFilter

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `callsigns` | array of string | yes |  |  |
| `classes` | array of string | yes |  |  |
| `military` | boolean | yes |  |  |
| `registrations` | array of string | yes |  |  |
| `skip_hidden_owner` | boolean | yes |  |  |
| `skip_medical` | boolean | yes |  |  |
| `types` | array of string | yes |  |  |

### ZoneHearableArea

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `outline` | array of object | yes |  | The corners, in order, the first not repeated. |
| `outline[].lat` | number | yes |  |  |
| `outline[].lon` | number | yes |  |  |
| `reach_m` | number | yes |  |  |
| `zone_id` | string | yes |  |  |

### ZoneWatch

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `status` | string | yes | one of `watching`, `not_watching`, `no_position`, `off` | watching: nothing listed means nothing is there. For the others aircraft may be missing. not_watching: no source has answered about it lately. no_position: it goes where you go, and where that is is not known. off: the zone is switched off. |
| `zone_id` | string | yes |  |  |
| `zone_name` | string | yes |  |  |
