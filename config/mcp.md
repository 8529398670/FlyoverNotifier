# FlyoverNotifier MCP tools

This file is generated: do not edit it. Change the tools next to their handlers and run `scripts/api_docs.sh`. Every route is in [api.md](api.md).

Every tool POST /mcp offers. Written by scripts/api_docs.sh from the registered tools; do not edit by hand. A key sees the tools its role allows (adminOnly ones need an admin key), and a tool whose feature is switched off answers like one that does not exist. route is the HTTP route the tool stands for, with the same rules; http_only are the routes a key may call that have no tool, and why.

|  |  |
|---|---|
| Endpoint | `POST /mcp` |
| Transport | Streamable HTTP, stateless: one JSON-RPC message per POST, a JSON reply |
| Auth | Authorization: Bearer <API key> |

| Tool | Route | Who | What |
|---|---|---|---|
| [`admin_cancel_login_link`](#admin_cancel_login_link) | [`POST /api/admin/users/{user_id}/cancel-login-link`](api.md#post-apiadminusersuser_idcancel-login-link) | admin keys | Stop an account's login link working (admin) |
| [`admin_cancel_login_link_bulk`](#admin_cancel_login_link_bulk) | [`POST /api/bulk/admin/users/cancel-login-link`](api.md#post-apibulkadminuserscancel-login-link) | admin keys | Stop an account's login link working, for many at once (admin) |
| [`admin_copy_user_data`](#admin_copy_user_data) | [`POST /api/admin/users/{user_id}/copy-from`](api.md#post-apiadminusersuser_idcopy-from) | admin keys | Copy another account's data into this one (admin) |
| [`admin_create_invite_link`](#admin_create_invite_link) | [`POST /api/admin/invite-links`](api.md#post-apiadmininvite-links) | admin keys | Create an invite link (admin) |
| [`admin_create_mirror`](#admin_create_mirror) | [`POST /api/admin/mirrors`](api.md#post-apiadminmirrors) | admin keys | Mirror one account's data into another (admin) |
| [`admin_create_user`](#admin_create_user) | [`POST /api/admin/users`](api.md#post-apiadminusers) | admin keys | Create an account (admin) |
| [`admin_create_view_link`](#admin_create_view_link) | [`POST /api/admin/users/{user_id}/view-links`](api.md#post-apiadminusersuser_idview-links) | admin keys | Make a view link to an account (admin) |
| [`admin_delete_invite_link`](#admin_delete_invite_link) | [`POST /api/admin/invite-links/{link_id}/delete`](api.md#post-apiadmininvite-linkslink_iddelete) | admin keys | Delete an invite link (admin) |
| [`admin_delete_invite_link_bulk`](#admin_delete_invite_link_bulk) | [`POST /api/bulk/admin/invite-links/delete`](api.md#post-apibulkadmininvite-linksdelete) | admin keys | Delete an invite link, for many at once (admin) |
| [`admin_delete_mirror`](#admin_delete_mirror) | [`POST /api/admin/mirrors/{mirror_id}/delete`](api.md#post-apiadminmirrorsmirror_iddelete) | admin keys | End a mirror (admin) |
| [`admin_delete_user`](#admin_delete_user) | [`POST /api/admin/users/{user_id}/delete`](api.md#post-apiadminusersuser_iddelete) | admin keys | Delete an account (admin) |
| [`admin_delete_user_bulk`](#admin_delete_user_bulk) | [`POST /api/bulk/admin/users/delete`](api.md#post-apibulkadminusersdelete) | admin keys | Delete an account, for many at once (admin) |
| [`admin_get_theme_defaults`](#admin_get_theme_defaults) | [`GET /api/admin/theme-defaults`](api.md#get-apiadmintheme-defaults) | admin keys | Default themes (admin) |
| [`admin_list_files`](#admin_list_files) | [`GET /api/admin/files`](api.md#get-apiadminfiles) | admin keys | List everyone's files (admin) |
| [`admin_list_invite_links`](#admin_list_invite_links) | [`GET /api/admin/invite-links`](api.md#get-apiadmininvite-links) | admin keys | List invite links (admin) |
| [`admin_list_mirrors`](#admin_list_mirrors) | [`GET /api/admin/mirrors`](api.md#get-apiadminmirrors) | admin keys | Mirrors between accounts (admin) |
| [`admin_list_user_sessions`](#admin_list_user_sessions) | [`GET /api/admin/users/{user_id}/sessions`](api.md#get-apiadminusersuser_idsessions) | admin keys | An account's signed-in devices (admin) |
| [`admin_list_users`](#admin_list_users) | [`GET /api/admin/users`](api.md#get-apiadminusers) | admin keys | List users (admin) |
| [`admin_list_view_links`](#admin_list_view_links) | [`GET /api/admin/users/{user_id}/view-links`](api.md#get-apiadminusersuser_idview-links) | admin keys | An account's view links (admin) |
| [`admin_place_providers_list`](#admin_place_providers_list) | [`GET /api/admin/place-providers`](api.md#get-apiadminplace-providers) | admin keys | The instance's keys for address search (admin) |
| [`admin_place_providers_set_key`](#admin_place_providers_set_key) | [`POST /api/admin/place-providers/{name}/key`](api.md#post-apiadminplace-providersnamekey) | admin keys | Set the instance's key for an address search (admin) |
| [`admin_reissue_login`](#admin_reissue_login) | [`POST /api/admin/users/{user_id}/reissue-login`](api.md#post-apiadminusersuser_idreissue-login) | admin keys | A new login link for an account (admin) |
| [`admin_rename_invite_link`](#admin_rename_invite_link) | [`POST /api/admin/invite-links/{link_id}/rename`](api.md#post-apiadmininvite-linkslink_idrename) | admin keys | Rename an invite link (admin) |
| [`admin_rename_user`](#admin_rename_user) | [`POST /api/admin/users/{user_id}/rename`](api.md#post-apiadminusersuser_idrename) | admin keys | Rename someone (admin) |
| [`admin_reset_two_factor`](#admin_reset_two_factor) | [`POST /api/admin/users/{user_id}/reset-two-factor`](api.md#post-apiadminusersuser_idreset-two-factor) | admin keys | Turn off an account's two-factor (admin) |
| [`admin_reset_two_factor_bulk`](#admin_reset_two_factor_bulk) | [`POST /api/bulk/admin/users/reset-two-factor`](api.md#post-apibulkadminusersreset-two-factor) | admin keys | Turn off an account's two-factor, for many at once (admin) |
| [`admin_restore_invite_link`](#admin_restore_invite_link) | [`POST /api/admin/invite-links/{link_id}/restore`](api.md#post-apiadmininvite-linkslink_idrestore) | admin keys | Undo deleting an invite link (admin) |
| [`admin_restore_invite_link_bulk`](#admin_restore_invite_link_bulk) | [`POST /api/bulk/admin/invite-links/restore`](api.md#post-apibulkadmininvite-linksrestore) | admin keys | Undo deleting an invite link, for many at once (admin) |
| [`admin_revoke_access`](#admin_revoke_access) | [`POST /api/admin/users/{user_id}/revoke-access`](api.md#post-apiadminusersuser_idrevoke-access) | admin keys | Revoke a user's access (admin) |
| [`admin_revoke_access_bulk`](#admin_revoke_access_bulk) | [`POST /api/bulk/admin/users/revoke-access`](api.md#post-apibulkadminusersrevoke-access) | admin keys | Revoke a user's access, for many at once (admin) |
| [`admin_revoke_invite_link`](#admin_revoke_invite_link) | [`POST /api/admin/invite-links/{link_id}/revoke`](api.md#post-apiadmininvite-linkslink_idrevoke) | admin keys | Switch off an invite link (admin) |
| [`admin_revoke_invite_link_bulk`](#admin_revoke_invite_link_bulk) | [`POST /api/bulk/admin/invite-links/revoke`](api.md#post-apibulkadmininvite-linksrevoke) | admin keys | Switch off an invite link, for many at once (admin) |
| [`admin_revoke_user_session`](#admin_revoke_user_session) | [`POST /api/admin/users/{user_id}/sessions/{session_id}/revoke`](api.md#post-apiadminusersuser_idsessionssession_idrevoke) | admin keys | Sign out one of an account's devices (admin) |
| [`admin_revoke_user_session_bulk`](#admin_revoke_user_session_bulk) | [`POST /api/bulk/admin/users/sessions/revoke`](api.md#post-apibulkadminuserssessionsrevoke) | admin keys | Sign out one of an account's devices, for many at once (admin) |
| [`admin_revoke_view_link`](#admin_revoke_view_link) | [`POST /api/admin/users/{user_id}/view-links/{link_id}/revoke`](api.md#post-apiadminusersuser_idview-linkslink_idrevoke) | admin keys | Stop an account's view link (admin) |
| [`admin_set_invite_link_limits`](#admin_set_invite_link_limits) | [`POST /api/admin/invite-links/{link_id}/limits`](api.md#post-apiadmininvite-linkslink_idlimits) | admin keys | Change an invite link's places and expiry (admin) |
| [`admin_set_theme_defaults`](#admin_set_theme_defaults) | [`POST /api/admin/theme-defaults`](api.md#post-apiadmintheme-defaults) | admin keys | Replace the default themes (admin) |
| [`admin_set_user_disabled`](#admin_set_user_disabled) | [`POST /api/admin/users/{user_id}/disabled`](api.md#post-apiadminusersuser_iddisabled) | admin keys | Disable or enable a user (admin) |
| [`admin_set_user_disabled_bulk`](#admin_set_user_disabled_bulk) | [`POST /api/bulk/admin/users/disabled`](api.md#post-apibulkadminusersdisabled) | admin keys | Disable or enable a user, for many at once (admin) |
| [`admin_set_user_expiry`](#admin_set_user_expiry) | [`POST /api/admin/users/{user_id}/expiry`](api.md#post-apiadminusersuser_idexpiry) | admin keys | Set when an account expires (admin) |
| [`admin_set_user_role`](#admin_set_user_role) | [`POST /api/admin/users/{user_id}/role`](api.md#post-apiadminusersuser_idrole) | admin keys | Change an account's role (admin) |
| [`admin_set_user_role_bulk`](#admin_set_user_role_bulk) | [`POST /api/bulk/admin/users/role`](api.md#post-apibulkadminusersrole) | admin keys | Change an account's role, for many at once (admin) |
| [`admin_set_user_theme`](#admin_set_user_theme) | [`POST /api/admin/users/{user_id}/theme`](api.md#post-apiadminusersuser_idtheme) | admin keys | Give an account a theme (admin) |
| [`admin_sources_list`](#admin_sources_list) | [`GET /api/admin/sources`](api.md#get-apiadminsources) | admin keys | The instance's keys for aircraft sources (admin) |
| [`admin_sources_set_key`](#admin_sources_set_key) | [`POST /api/admin/sources/{name}/key`](api.md#post-apiadminsourcesnamekey) | admin keys | Set the instance's key for a source (admin) |
| [`admin_storage`](#admin_storage) | [`GET /api/admin/storage`](api.md#get-apiadminstorage) | admin keys | Storage for everyone (admin) |
| [`admin_switch_on_invite_link`](#admin_switch_on_invite_link) | [`POST /api/admin/invite-links/{link_id}/switch-on`](api.md#post-apiadmininvite-linkslink_idswitch-on) | admin keys | Switch an invite link back on (admin) |
| [`admin_switch_on_invite_link_bulk`](#admin_switch_on_invite_link_bulk) | [`POST /api/bulk/admin/invite-links/switch-on`](api.md#post-apibulkadmininvite-linksswitch-on) | admin keys | Switch an invite link back on, for many at once (admin) |
| [`admin_sync_mirror`](#admin_sync_mirror) | [`POST /api/admin/mirrors/{mirror_id}/sync`](api.md#post-apiadminmirrorsmirror_idsync) | admin keys | Bring a mirror up to date now (admin) |
| [`aircraft_flight`](#aircraft_flight) | [`GET /api/aircraft/{hex}/flight`](api.md#get-apiaircrafthexflight) | any key | Where an aircraft is flying from and to, and where it has been |
| [`aircraft_list`](#aircraft_list) | [`GET /api/aircraft`](api.md#get-apiaircraft) | any key | Aircraft on the map, or around you and your zones |
| [`airports_search`](#airports_search) | [`GET /api/airports`](api.md#get-apiairports) | any key | Find an airport |
| [`alert_live`](#alert_live) | [`GET /api/alerts/{id}/live`](api.md#get-apialertsidlive) | any key | Follow a past alert's aircraft |
| [`alert_replay`](#alert_replay) | [`GET /api/alerts/{id}/replay`](api.md#get-apialertsidreplay) | any key | The flight behind a past alert |
| [`alerts_flying`](#alerts_flying) | [`GET /api/alerts/flying`](api.md#get-apialertsflying) | any key | Which past alerts' aircraft are still in the air |
| [`alerts_list`](#alerts_list) | [`GET /api/alerts`](api.md#get-apialerts) | any key | Your past alerts |
| [`cancel_my_login_link`](#cancel_my_login_link) | [`POST /api/account/login-link/cancel`](api.md#post-apiaccountlogin-linkcancel) | any key | Stop your own login link working |
| [`create_my_login_link`](#create_my_login_link) | [`POST /api/account/login-link`](api.md#post-apiaccountlogin-link) | any key | A login link for yourself |
| [`elevation_lookup`](#elevation_lookup) | [`POST /api/elevation`](api.md#post-apielevation) | any key | Look up the ground's height |
| [`files_delete`](#files_delete) | [`POST /api/files/{file_id}/delete`](api.md#post-apifilesfile_iddelete) | any key | Delete a file |
| [`files_delete_bulk`](#files_delete_bulk) | [`POST /api/bulk/files/delete`](api.md#post-apibulkfilesdelete) | any key | Delete a file, for many at once |
| [`files_download_url`](#files_download_url) | [`GET /api/files/{file_id}/download`](api.md#get-apifilesfile_iddownload) | any key | Where to download a file |
| [`files_finish_upload`](#files_finish_upload) | [`POST /api/files/{file_id}/finish`](api.md#post-apifilesfile_idfinish) | any key | Finish an upload |
| [`files_get`](#files_get) | [`GET /api/files/{file_id}`](api.md#get-apifilesfile_id) | any key | One of your files |
| [`files_list`](#files_list) | [`GET /api/files`](api.md#get-apifiles) | any key | List your files |
| [`files_rename`](#files_rename) | [`POST /api/files/{file_id}/rename`](api.md#post-apifilesfile_idrename) | any key | Rename a file |
| [`files_restore`](#files_restore) | [`POST /api/files/{file_id}/restore`](api.md#post-apifilesfile_idrestore) | any key | Restore a deleted file |
| [`files_restore_bulk`](#files_restore_bulk) | [`POST /api/bulk/files/restore`](api.md#post-apibulkfilesrestore) | any key | Restore a deleted file, for many at once |
| [`files_start_upload`](#files_start_upload) | [`POST /api/files`](api.md#post-apifiles) | any key | Start uploading a file |
| [`label_my_session`](#label_my_session) | [`POST /api/account/sessions/{session_id}/label`](api.md#post-apiaccountsessionssession_idlabel) | any key | Name one of your devices |
| [`list_my_sessions`](#list_my_sessions) | [`GET /api/account/sessions`](api.md#get-apiaccountsessions) | any key | Your signed-in devices |
| [`list_team`](#list_team) | [`GET /api/team`](api.md#get-apiteam) | any key | List team |
| [`location_forget`](#location_forget) | [`POST /api/location/forget`](api.md#post-apilocationforget) | any key | Stop following you |
| [`location_set`](#location_set) | [`POST /api/location`](api.md#post-apilocation) | any key | Say where you are |
| [`mint_api_key`](#mint_api_key) | [`POST /api/keys/self/mint`](api.md#post-apikeysselfmint) | any key | Make a short-lived key for an agent |
| [`my_storage`](#my_storage) | [`GET /api/account/storage`](api.md#get-apiaccountstorage) | any key | Your storage |
| [`notifications_get`](#notifications_get) | [`GET /api/notifications`](api.md#get-apinotifications) | any key | How alerts reach you |
| [`notifications_pushover_sounds`](#notifications_pushover_sounds) | [`GET /api/notifications/pushover/sounds`](api.md#get-apinotificationspushoversounds) | any key | List the sounds Pushover can play |
| [`notifications_remove_device`](#notifications_remove_device) | [`POST /api/notifications/devices/{device_id}/delete`](api.md#post-apinotificationsdevicesdevice_iddelete) | any key | Stop alerts to a device |
| [`notifications_set_ipb_key`](#notifications_set_ipb_key) | [`POST /api/notifications/ipb-key`](api.md#post-apinotificationsipb-key) | any key | Set your iPB key |
| [`notifications_set_pushover`](#notifications_set_pushover) | [`POST /api/notifications/pushover`](api.md#post-apinotificationspushover) | any key | Set up Pushover |
| [`notifications_set_units`](#notifications_set_units) | [`POST /api/notifications/units`](api.md#post-apinotificationsunits) | any key | Choose miles or kilometers |
| [`notifications_test`](#notifications_test) | [`POST /api/notifications/test`](api.md#post-apinotificationstest) | any key | Send yourself a test |
| [`notifications_use_everywhere`](#notifications_use_everywhere) | [`POST /api/notifications/use-everywhere`](api.md#post-apinotificationsuse-everywhere) | any key | Switch a way to send on or off for all your zones |
| [`overhead`](#overhead) | [`GET /api/overhead`](api.md#get-apioverhead) | any key | What is over your zones now, and what is about to be |
| [`passes_list`](#passes_list) | [`GET /api/passes`](api.md#get-apipasses) | any key | What has flown over your zones |
| [`places_history`](#places_history) | [`GET /api/places/history`](api.md#get-apiplaceshistory) | any key | Your past searches |
| [`places_history_clear`](#places_history_clear) | [`POST /api/places/history/clear`](api.md#post-apiplaceshistoryclear) | any key | Forget your past searches |
| [`places_providers`](#places_providers) | [`GET /api/places/providers`](api.md#get-apiplacesproviders) | any key | Who finds places for you |
| [`places_resolve`](#places_resolve) | [`POST /api/places/resolve`](api.md#post-apiplacesresolve) | any key | Pick a suggested place |
| [`places_search`](#places_search) | [`POST /api/places/search`](api.md#post-apiplacessearch) | any key | Find a place by name |
| [`places_set_key`](#places_set_key) | [`POST /api/places/providers/{name}/key`](api.md#post-apiplacesprovidersnamekey) | any key | Set your own key for an address search |
| [`places_set_provider`](#places_set_provider) | [`POST /api/places/provider`](api.md#post-apiplacesprovider) | any key | Choose who finds places for you |
| [`places_suggest`](#places_suggest) | [`POST /api/places/suggest`](api.md#post-apiplacessuggest) | any key | Suggest places while someone types |
| [`plane_alerts_create`](#plane_alerts_create) | [`POST /api/plane-alerts`](api.md#post-apiplane-alerts) | any key | Create a plane alert |
| [`plane_alerts_delete`](#plane_alerts_delete) | [`POST /api/plane-alerts/{plane_alert_id}/delete`](api.md#post-apiplane-alertsplane_alert_iddelete) | any key | Delete a plane alert |
| [`plane_alerts_list`](#plane_alerts_list) | [`GET /api/plane-alerts`](api.md#get-apiplane-alerts) | any key | List your plane alerts |
| [`plane_alerts_restore`](#plane_alerts_restore) | [`POST /api/plane-alerts/{plane_alert_id}/restore`](api.md#post-apiplane-alertsplane_alert_idrestore) | any key | Put a deleted plane alert back |
| [`plane_alerts_update`](#plane_alerts_update) | [`POST /api/plane-alerts/{plane_alert_id}`](api.md#post-apiplane-alertsplane_alert_id) | any key | Change a plane alert |
| [`rename_account`](#rename_account) | [`POST /api/account/rename`](api.md#post-apiaccountrename) | any key | Rename your account |
| [`revoke_my_other_sessions`](#revoke_my_other_sessions) | [`POST /api/account/sessions/revoke-others`](api.md#post-apiaccountsessionsrevoke-others) | any key | Sign out all your devices |
| [`revoke_my_session`](#revoke_my_session) | [`POST /api/account/sessions/{session_id}/revoke`](api.md#post-apiaccountsessionssession_idrevoke) | any key | Sign out one of your devices |
| [`revoke_my_session_bulk`](#revoke_my_session_bulk) | [`POST /api/bulk/account/sessions/revoke`](api.md#post-apibulkaccountsessionsrevoke) | any key | Sign out one of your devices, for many at once |
| [`saved_maps_create`](#saved_maps_create) | [`POST /api/saved-maps`](api.md#post-apisaved-maps) | any key | Create a map |
| [`saved_maps_delete`](#saved_maps_delete) | [`POST /api/saved-maps/{map_id}/delete`](api.md#post-apisaved-mapsmap_iddelete) | any key | Delete a map |
| [`saved_maps_list`](#saved_maps_list) | [`GET /api/saved-maps`](api.md#get-apisaved-maps) | any key | List your maps |
| [`saved_maps_restore`](#saved_maps_restore) | [`POST /api/saved-maps/{map_id}/restore`](api.md#post-apisaved-mapsmap_idrestore) | any key | Put a deleted map back |
| [`saved_maps_set_item`](#saved_maps_set_item) | [`POST /api/saved-maps/{map_id}/items`](api.md#post-apisaved-mapsmap_iditems) | any key | Put a zone or plane alert on a map, or take it off |
| [`saved_maps_share`](#saved_maps_share) | [`POST /api/saved-maps/{map_id}/link`](api.md#post-apisaved-mapsmap_idlink) | any key | Say who can open a map, and at what address |
| [`saved_maps_update`](#saved_maps_update) | [`POST /api/saved-maps/{map_id}`](api.md#post-apisaved-mapsmap_id) | any key | Change a map |
| [`set_shortcuts`](#set_shortcuts) | [`POST /api/account/shortcuts`](api.md#post-apiaccountshortcuts) | any key | Change your keyboard shortcuts |
| [`set_theme`](#set_theme) | [`POST /api/account/theme`](api.md#post-apiaccounttheme) | any key | Pick your theme |
| [`set_themes`](#set_themes) | [`POST /api/account/themes`](api.md#post-apiaccountthemes) | any key | Replace your own themes |
| [`shared_maps_copy`](#shared_maps_copy) | [`POST /api/shared-maps/{ending}/copy`](api.md#post-apishared-mapsendingcopy) | any key | Copy a shared map to your own |
| [`sources_list`](#sources_list) | [`GET /api/sources`](api.md#get-apisources) | any key | Your aircraft sources |
| [`sources_set_enabled`](#sources_set_enabled) | [`POST /api/sources/{name}/enabled`](api.md#post-apisourcesnameenabled) | any key | Choose whether a source is used for you |
| [`sources_set_key`](#sources_set_key) | [`POST /api/sources/{name}/key`](api.md#post-apisourcesnamekey) | any key | Set your own key for a source |
| [`sources_set_shared`](#sources_set_shared) | [`POST /api/sources/shared`](api.md#post-apisourcesshared) | any key | Choose whether you see shared positions |
| [`whoami`](#whoami) | [`GET /api/me`](api.md#get-apime) | any key | Who am I |
| [`zone_analysis`](#zone_analysis) | [`GET /api/zones/{zone_id}/analysis`](api.md#get-apizoneszone_idanalysis) | any key | What usually flies near one of your zones |
| [`zones_create`](#zones_create) | [`POST /api/zones`](api.md#post-apizones) | any key | Create a zone |
| [`zones_delete`](#zones_delete) | [`POST /api/zones/{zone_id}/delete`](api.md#post-apizoneszone_iddelete) | any key | Delete a zone |
| [`zones_hearable`](#zones_hearable) | [`GET /api/zones/hearable`](api.md#get-apizoneshearable) | any key | Where an aircraft counts as hearable from your zones |
| [`zones_hearable_preview`](#zones_hearable_preview) | [`POST /api/zones/hearable/preview`](api.md#post-apizoneshearablepreview) | any key | Where an aircraft would count as hearable from a zone that is not saved |
| [`zones_leave`](#zones_leave) | [`POST /api/zones/{zone_id}/leave`](api.md#post-apizoneszone_idleave) | any key | Say that you have left a zone |
| [`zones_list`](#zones_list) | [`GET /api/zones`](api.md#get-apizones) | any key | List your zones |
| [`zones_restore`](#zones_restore) | [`POST /api/zones/{zone_id}/restore`](api.md#post-apizoneszone_idrestore) | any key | Put a deleted zone back |
| [`zones_switch`](#zones_switch) | [`POST /api/zones/{zone_id}/switch`](api.md#post-apizoneszone_idswitch) | any key | Turn a zone on or off for a while |
| [`zones_update`](#zones_update) | [`POST /api/zones/{zone_id}`](api.md#post-apizoneszone_id) | any key | Change a zone |
| [`zones_watch`](#zones_watch) | [`POST /api/zones/{zone_id}/watch`](api.md#post-apizoneszone_idwatch) | any key | Watch a zone for a while |

## admin_cancel_login_link

Void an account's live login link without making a new one: a link that went somewhere it should not have. Devices it already signed in stay signed in; admin_revoke_access ends those too. Answers with removed: 0 or 1.

|  |  |
|---|---|
| Route | [`POST /api/admin/users/{user_id}/cancel-login-link`](api.md#post-apiadminusersuser_idcancel-login-link) |
| Read only | no |
| Destructive | yes |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `user_id` | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |

## admin_cancel_login_link_bulk

Runs admin_cancel_login_link once per item: items holds each call's arguments, shared the arguments they have in common (an item's own win). In order; one failing does not stop the rest, and the reply says how each went. At most 100 items.

|  |  |
|---|---|
| Route | [`POST /api/bulk/admin/users/cancel-login-link`](api.md#post-apibulkadminuserscancel-login-link) |
| Read only | no |
| Destructive | yes |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `items` | array of object | yes |  | One entry per thing to change: its id, and any field that differs from shared. |
| `items[].user_id` | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |
| `shared` | object | no |  | Fields every item gets, unless the item sets its own. |

## admin_copy_user_data

Copies what from_user_id made in the app (its themes and shortcuts, its files, and the app's own records) to user_id, as new records, in one step: all of it or none. Sessions, API keys, login and invite links, webhooks, the password, the PIN and two-factor are never copied. Themes and shortcuts are copied only to an account with none of its own. 409 when either account is the owner, an owner seat or a service account; the owner rule applies to both accounts. dry_run says what would be copied and writes nothing.

|  |  |
|---|---|
| Route | [`POST /api/admin/users/{user_id}/copy-from`](api.md#post-apiadminusersuser_idcopy-from) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `dry_run` | boolean | no |  | Say what would be copied, and write nothing. |
| `from_user_id` | integer | yes | at least 1 | The account whose data is copied. user_id, in the path, receives the copy. |
| `on_name_clash` | string | no | one of `suffix`, `merge`, `skip` | A record whose name the target already has: suffix (the default) copies it with " (from <source's name>)" added; merge puts its items into the target's record of that name where the part supports it, and is suffix elsewhere; skip leaves it out. |
| `user_id` | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |

## admin_create_invite_link

One link for a group: each person who opens it joins as a new account with role (user, the default, or viewer), up to max_uses people, for days days. Answers with join_url (shown only now) and the link's details. Revoking or deleting this API key switches the link off.

|  |  |
|---|---|
| Route | [`POST /api/admin/invite-links`](api.md#post-apiadmininvite-links) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `days` | integer | yes | 1 to 365 |  |
| `label` | string | yes | 1 to 80 characters |  |
| `max_uses` | integer | yes | 1 to 1000 |  |
| `role` | string | no | one of `user`, `viewer`; default `user` | The role each person who joins gets: user, or viewer (reads only). |

## admin_create_mirror

Copies what from_user_id makes in the app to to_user_id, and keeps the copies current: new records, changes and deletes follow within about a minute. two_way mirrors to_user_id's back as well; when a record changed on both sides, the later change wins. Records that arrived through a mirror are never mirrored onward. The parts are copy-from's (themes and shortcuts are not mirrored); the refusals are copy-from's, plus 409 when the two accounts already have a mirror. The first sync runs now, and the reply carries its report.

|  |  |
|---|---|
| Route | [`POST /api/admin/mirrors`](api.md#post-apiadminmirrors) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `from_user_id` | integer | yes | at least 1 | The account whose data is mirrored. |
| `on_name_clash` | string | no | one of `suffix`, `merge`, `skip` | A record whose name the other account already has: suffix (the default) copies it with " (from <name>)" added; skip leaves it out. merge is suffix here. |
| `to_user_id` | integer | yes | at least 1 | The account that receives the copies. |
| `two_way` | boolean | no |  | Mirror to_user_id's data back to from_user_id too. When a record changed on both sides, the later change wins. |

## admin_create_user

Make a new account and its first login link, to hand to the person. role is admin, user or viewer (reads only). account_expires_at, when given, is when the account stops working. Answers with user_id and the link. Answers with login_url (open it to sign in; it works once unless max_uses says otherwise), expires_at and max_uses. Any older link the account could still use stops working; its signed-in devices stay signed in. Revoking or deleting this API key voids the link while it is unused, and signs out every device it signed in.

|  |  |
|---|---|
| Route | [`POST /api/admin/users`](api.md#post-apiadminusers) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `account_expires_at` | string (date-time) or null | no |  | When the account stops working (RFC 3339). Left out: never. expires_in_minutes is the login link's expiry, not this. |
| `display_name` | string | yes | 1 to 80 characters |  |
| `expires_in_minutes` | integer or null | no | 0 to 525600 | 0 never expires. Default auth.login_token_ttl_seconds for a link that works once, auth.multi_use_login_token_ttl_seconds otherwise. |
| `kind` | string | no | one of `person`, `service`; default `person` | person, the default. service is refused (403 service_account): a service account is made by Connect on the owner's API keys screen. |
| `max_uses` | integer or null | no | 0 to 1000 | Sign-ins the link allows: 1-1000, or 0 for unlimited. Default 1. |
| `role` | string | yes | one of `admin`, `user`, `viewer` |  |

## admin_create_view_link

A link that shows the account to whoever opens it, read-only, with no sign-in: what the person sees, minus their sign-in settings. It lasts 7 days and any number of visits unless you say otherwise. The owner rule applies; an owner seat and a service account have none. The path is shown only now.

|  |  |
|---|---|
| Route | [`POST /api/admin/users/{user_id}/view-links`](api.md#post-apiadminusersuser_idview-links) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `auto_open` | boolean | no |  | Open the view as soon as the link is visited, without the visitor pressing Open view. Needs max_uses 0 (unlimited). Default false. |
| `expires_in_minutes` | integer or null | no | 0 to 525600 | 0 never expires. Default 10080 (7 days). |
| `label` | string | no | at most 80 characters | What the link is for, shown in the list of links. At most 80 characters. |
| `max_uses` | integer or null | no | 0 to 1000 | Visits the link allows: 1-1000, or 0 (the default) for unlimited. |
| `show_banner` | boolean | no |  | Show the visitor a banner saying whose account this is, read-only, with a Stop viewing button. Default false: the view is read-only either way, with nothing saying so. |
| `user_id` | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |

## admin_delete_invite_link

Take an invite link off the list and stop it working. The accounts it made stay. admin_restore_invite_link undoes it for a few minutes.

|  |  |
|---|---|
| Route | [`POST /api/admin/invite-links/{link_id}/delete`](api.md#post-apiadmininvite-linkslink_iddelete) |
| Read only | no |
| Destructive | yes |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `link_id` | string | yes |  | The link's id, from GET /api/admin/invite-links (admin_list_invite_links over MCP). |

## admin_delete_invite_link_bulk

Runs admin_delete_invite_link once per item: items holds each call's arguments, shared the arguments they have in common (an item's own win). In order; one failing does not stop the rest, and the reply says how each went. At most 100 items.

|  |  |
|---|---|
| Route | [`POST /api/bulk/admin/invite-links/delete`](api.md#post-apibulkadmininvite-linksdelete) |
| Read only | no |
| Destructive | yes |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `items` | array of object | yes |  | One entry per thing to change: its id, and any field that differs from shared. |
| `items[].link_id` | string | yes |  | The link's id, from GET /api/admin/invite-links (admin_list_invite_links over MCP). |
| `shared` | object | no |  | Fields every item gets, unless the item sets its own. |

## admin_delete_mirror

The mirror stops. Its copies stay, as ordinary records of the account they are in, unless remove_copies is true.

|  |  |
|---|---|
| Route | [`POST /api/admin/mirrors/{mirror_id}/delete`](api.md#post-apiadminmirrorsmirror_iddelete) |
| Read only | no |
| Destructive | yes |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `mirror_id` | integer | yes | at least 1 | The mirror's id, from GET /api/admin/mirrors (admin_list_mirrors over MCP). |
| `remove_copies` | boolean | no |  | Delete the copies the mirror made too. Without it they stay, as ordinary records of the account they are in. |

## admin_delete_user

Remove an account for good, with its sessions, login link and API keys. Cannot be undone: admin_set_user_disabled is the reversible version. Only the owner deletes an admin; nobody deletes the owner or themselves.

|  |  |
|---|---|
| Route | [`POST /api/admin/users/{user_id}/delete`](api.md#post-apiadminusersuser_iddelete) |
| Read only | no |
| Destructive | yes |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `moved` | boolean | no |  | true once the account moved to another instance and the import there answered: each kind of record then removes here what the move took along (AUTH-89). |
| `user_id` | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |

## admin_delete_user_bulk

Runs admin_delete_user once per item: items holds each call's arguments, shared the arguments they have in common (an item's own win). In order; one failing does not stop the rest, and the reply says how each went. At most 100 items.

|  |  |
|---|---|
| Route | [`POST /api/bulk/admin/users/delete`](api.md#post-apibulkadminusersdelete) |
| Read only | no |
| Destructive | yes |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `items` | array of object | yes |  | One entry per thing to change: its id, and any field that differs from shared. |
| `items[].moved` | boolean | no |  | true once the account moved to another instance and the import there answered: each kind of record then removes here what the move took along (AUTH-89). |
| `items[].user_id` | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |
| `shared` | object | no |  | Fields every item gets, unless the item sets its own. |
| `shared.moved` | boolean | no |  | true once the account moved to another instance and the import there answered: each kind of record then removes here what the move took along (AUTH-89). |

## admin_get_theme_defaults

The theme list everyone without their own list sees. themes is null while the built-in ones apply.

|  |  |
|---|---|
| Route | [`GET /api/admin/theme-defaults`](api.md#get-apiadmintheme-defaults) |
| Read only | yes |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|

## admin_list_files

Every account's files, a page at a time, with whose each one is (user_id, user_name). next is the offset of the following page, or null on the last one.

|  |  |
|---|---|
| Route | [`GET /api/admin/files`](api.md#get-apiadminfiles) |
| Read only | yes |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `dir` | string | no | one of `asc`, `desc` | Default asc. |
| `limit` | integer | no | 1 to 1000; default `200` | Rows to return. Default 200. |
| `offset` | integer | no | at least 0 | Rows to skip: the next value of the previous page. |
| `q` | string | no |  | Keep files whose name or owner contains this, in any case. |
| `sort` | string | no | one of `name`, `user_name`, `size`, `created_at` | Field to sort the whole list by. Rows without it go last. |

## admin_list_invite_links

Group invite links, a page at a time: label, places used and left, expiry, and whether each still works. The links themselves are never shown again after creation. next is the offset of the following page, or null on the last one.

|  |  |
|---|---|
| Route | [`GET /api/admin/invite-links`](api.md#get-apiadmininvite-links) |
| Read only | yes |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `dir` | string | no | one of `asc`, `desc` | Default asc. |
| `limit` | integer | no | 1 to 1000; default `200` | Rows to return. Default 200. |
| `offset` | integer | no | at least 0 | Rows to skip: the next value of the previous page. |
| `q` | string | no |  | Keep links whose label or maker contains this, in any case. |
| `sort` | string | no | one of `label`, `used`, `expires_at` | Field to sort the whole list by. Rows without it go last. |

## admin_list_mirrors

Every mirror, or with user_id only those that account is on, with each one's last sync, its report and any error.

|  |  |
|---|---|
| Route | [`GET /api/admin/mirrors`](api.md#get-apiadminmirrors) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `user_id` | integer | no | at least 0 | Only the mirrors this account is on, either side. |

## admin_list_user_sessions

Where an account is signed in: every session, with when it started and was last seen. Addresses are shown to the owner and service accounts only. Nobody sees the owner's, and only the owner sees another admin's.

|  |  |
|---|---|
| Route | [`GET /api/admin/users/{user_id}/sessions`](api.md#get-apiadminusersuser_idsessions) |
| Read only | yes |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `limit` | integer | no | 1 to 1000; default `200` | Rows to return. Default 200. |
| `offset` | integer | no | at least 0 | Rows to skip: the next value of the previous page. |
| `user_id` | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |

## admin_list_users

Accounts, a page at a time, including disabled ones, with each one's role and which is the owner. next is the offset of the following page, or null on the last one.

|  |  |
|---|---|
| Route | [`GET /api/admin/users`](api.md#get-apiadminusers) |
| Read only | yes |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `dir` | string | no | one of `asc`, `desc` | Default asc. |
| `limit` | integer | no | 1 to 1000; default `200` | Rows to return. Default 200. |
| `offset` | integer | no | at least 0 | Rows to skip: the next value of the previous page. |
| `q` | string | no |  | Keep accounts whose name or username contains this, in any case. |
| `sort` | string | no | one of `display_name`, `role`, `disabled`, `created_at` | Field to sort the whole list by. Rows without it go last. |

## admin_list_view_links

The account's view links, newest first, with what each allows and whether it still opens the account. Revoked and expired ones stay listed for 30 days.

|  |  |
|---|---|
| Route | [`GET /api/admin/users/{user_id}/view-links`](api.md#get-apiadminusersuser_idview-links) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `user_id` | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |

## admin_place_providers_list

The address searches that take a key, and whether this instance has one for everyone in it. A key itself is never shown.

|  |  |
|---|---|
| Route | [`GET /api/admin/place-providers`](api.md#get-apiadminplace-providers) |
| Read only | yes |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|

## admin_place_providers_set_key

Used for everyone in this instance who has no key of their own, in place of the server's. It is stored encrypted and never shown again. An empty key removes it.

|  |  |
|---|---|
| Route | [`POST /api/admin/place-providers/{name}/key`](api.md#post-apiadminplace-providersnamekey) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `key` | string | yes | at most 512 characters | Stored encrypted and never shown again. Empty removes it. |
| `name` | string | yes |  | The provider's name, as the list of providers gives it. |

## admin_reissue_login

For someone who lost their device or their link: a fresh login link for their account. Answers with login_url (open it to sign in; it works once unless max_uses says otherwise), expires_at and max_uses. Any older link the account could still use stops working; its signed-in devices stay signed in. Revoking or deleting this API key voids the link while it is unused, and signs out every device it signed in.

|  |  |
|---|---|
| Route | [`POST /api/admin/users/{user_id}/reissue-login`](api.md#post-apiadminusersuser_idreissue-login) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `expires_in_minutes` | integer or null | no | 0 to 525600 | 0 never expires. Default auth.login_token_ttl_seconds for a link that works once, auth.multi_use_login_token_ttl_seconds otherwise. |
| `max_uses` | integer or null | no | 0 to 1000 | Sign-ins the link allows: 1-1000, or 0 for unlimited. Default 1. |
| `user_id` | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |

## admin_rename_invite_link

Change the label people see on an invite link's join page (1-80 characters). expect, when given, is the label you think it has now.

|  |  |
|---|---|
| Route | [`POST /api/admin/invite-links/{link_id}/rename`](api.md#post-apiadmininvite-linkslink_idrename) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `expect` | string or null | no |  | The label you think it has. Answers 409 if it has another. |
| `label` | string | yes | 1 to 80 characters | 1-80 characters. |
| `link_id` | string | yes |  | The link's id, from GET /api/admin/invite-links (admin_list_invite_links over MCP). |

## admin_rename_user

Change another account's display name (1-80 characters). Only the owner, or an instance admin, renames an admin. expect, when given, is the name you think it has now; if it changed meanwhile the rename is refused with the current name.

|  |  |
|---|---|
| Route | [`POST /api/admin/users/{user_id}/rename`](api.md#post-apiadminusersuser_idrename) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `display_name` | string | yes | 1 to 80 characters | 1-80 characters. |
| `expect` | string or null | no |  | The name you think they have. Answers 409 if it is another. |
| `user_id` | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |

## admin_reset_two_factor

For someone who lost both their phone and their recovery codes: switches their two-factor sign-in off so a login link lets them in again. Only the owner resets an admin's; the owner's is reset from a shell.

|  |  |
|---|---|
| Route | [`POST /api/admin/users/{user_id}/reset-two-factor`](api.md#post-apiadminusersuser_idreset-two-factor) |
| Read only | no |
| Destructive | yes |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `user_id` | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |

## admin_reset_two_factor_bulk

Runs admin_reset_two_factor once per item: items holds each call's arguments, shared the arguments they have in common (an item's own win). In order; one failing does not stop the rest, and the reply says how each went. At most 100 items.

|  |  |
|---|---|
| Route | [`POST /api/bulk/admin/users/reset-two-factor`](api.md#post-apibulkadminusersreset-two-factor) |
| Read only | no |
| Destructive | yes |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `items` | array of object | yes |  | One entry per thing to change: its id, and any field that differs from shared. |
| `items[].user_id` | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |
| `shared` | object | no |  | Fields every item gets, unless the item sets its own. |

## admin_restore_invite_link

Bring back an invite link deleted in the last few minutes, working as before. The link then counts as this key's: revoking the key switches it off.

|  |  |
|---|---|
| Route | [`POST /api/admin/invite-links/{link_id}/restore`](api.md#post-apiadmininvite-linkslink_idrestore) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `link_id` | string | yes |  | The link's id, from GET /api/admin/invite-links (admin_list_invite_links over MCP). |

## admin_restore_invite_link_bulk

Runs admin_restore_invite_link once per item: items holds each call's arguments, shared the arguments they have in common (an item's own win). In order; one failing does not stop the rest, and the reply says how each went. At most 100 items.

|  |  |
|---|---|
| Route | [`POST /api/bulk/admin/invite-links/restore`](api.md#post-apibulkadmininvite-linksrestore) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `items` | array of object | yes |  | One entry per thing to change: its id, and any field that differs from shared. |
| `items[].link_id` | string | yes |  | The link's id, from GET /api/admin/invite-links (admin_list_invite_links over MCP). |
| `shared` | object | no |  | Fields every item gets, unless the item sets its own. |

## admin_revoke_access

For an account that may be compromised: ends every session and voids its live login link and every API key it holds, at once. The account stays enabled; admin_reissue_login lets its owner back in. The owner and your own account cannot be revoked.

|  |  |
|---|---|
| Route | [`POST /api/admin/users/{user_id}/revoke-access`](api.md#post-apiadminusersuser_idrevoke-access) |
| Read only | no |
| Destructive | yes |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `user_id` | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |

## admin_revoke_access_bulk

Runs admin_revoke_access once per item: items holds each call's arguments, shared the arguments they have in common (an item's own win). In order; one failing does not stop the rest, and the reply says how each went. At most 100 items.

|  |  |
|---|---|
| Route | [`POST /api/bulk/admin/users/revoke-access`](api.md#post-apibulkadminusersrevoke-access) |
| Read only | no |
| Destructive | yes |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `items` | array of object | yes |  | One entry per thing to change: its id, and any field that differs from shared. |
| `items[].user_id` | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |
| `shared` | object | no |  | Fields every item gets, unless the item sets its own. |

## admin_revoke_invite_link

Stop an invite link from letting anyone else join or sign in through it. Accounts it already made keep working. Cannot be switched back on.

|  |  |
|---|---|
| Route | [`POST /api/admin/invite-links/{link_id}/revoke`](api.md#post-apiadmininvite-linkslink_idrevoke) |
| Read only | no |
| Destructive | yes |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `link_id` | string | yes |  | The link's id, from GET /api/admin/invite-links (admin_list_invite_links over MCP). |

## admin_revoke_invite_link_bulk

Runs admin_revoke_invite_link once per item: items holds each call's arguments, shared the arguments they have in common (an item's own win). In order; one failing does not stop the rest, and the reply says how each went. At most 100 items.

|  |  |
|---|---|
| Route | [`POST /api/bulk/admin/invite-links/revoke`](api.md#post-apibulkadmininvite-linksrevoke) |
| Read only | no |
| Destructive | yes |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `items` | array of object | yes |  | One entry per thing to change: its id, and any field that differs from shared. |
| `items[].link_id` | string | yes |  | The link's id, from GET /api/admin/invite-links (admin_list_invite_links over MCP). |
| `shared` | object | no |  | Fields every item gets, unless the item sets its own. |

## admin_revoke_user_session

End one of an account's sessions, rather than all of them with admin_revoke_access.

|  |  |
|---|---|
| Route | [`POST /api/admin/users/{user_id}/sessions/{session_id}/revoke`](api.md#post-apiadminusersuser_idsessionssession_idrevoke) |
| Read only | no |
| Destructive | yes |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `session_id` | string | yes |  | The device's id, from GET /api/account/sessions or GET /api/admin/users/{user_id}/sessions (list_my_sessions or admin_list_user_sessions over MCP). |
| `user_id` | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |

## admin_revoke_user_session_bulk

Runs admin_revoke_user_session once per item: items holds each call's arguments, shared the arguments they have in common (an item's own win). In order; one failing does not stop the rest, and the reply says how each went. At most 100 items.

|  |  |
|---|---|
| Route | [`POST /api/bulk/admin/users/sessions/revoke`](api.md#post-apibulkadminuserssessionsrevoke) |
| Read only | no |
| Destructive | yes |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `items` | array of object | yes |  | One entry per thing to change: its id, and any field that differs from shared. |
| `items[].session_id` | string | yes |  | The device's id, from GET /api/account/sessions or GET /api/admin/users/{user_id}/sessions (list_my_sessions or admin_list_user_sessions over MCP). |
| `items[].user_id` | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |
| `shared` | object | no |  | Fields every item gets, unless the item sets its own. |

## admin_revoke_view_link

The link stops working, and every view it has open ends. The owner rule applies.

|  |  |
|---|---|
| Route | [`POST /api/admin/users/{user_id}/view-links/{link_id}/revoke`](api.md#post-apiadminusersuser_idview-linkslink_idrevoke) |
| Read only | no |
| Destructive | yes |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `link_id` | string | yes | 1 to 64 characters | The link's id, from the list of the account's view links. |
| `user_id` | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |

## admin_set_invite_link_limits

Set how many people the link may take in (never fewer than have joined) and, when days is given, a new expiry counted from now. The link then counts as this key's: revoking the key switches it off.

|  |  |
|---|---|
| Route | [`POST /api/admin/invite-links/{link_id}/limits`](api.md#post-apiadmininvite-linkslink_idlimits) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `days` | integer or null | no | 1 to 365 | Counted from now. Leave out to keep the expiry. |
| `link_id` | string | yes |  | The link's id, from GET /api/admin/invite-links (admin_list_invite_links over MCP). |
| `max_uses` | integer | yes | 1 to 1000 | Not fewer than have joined. |

## admin_set_theme_defaults

Replace the theme list everyone without their own list sees, 1 to 40 themes in the Theme schema of the API reference. null puts the built-in themes back.

|  |  |
|---|---|
| Route | [`POST /api/admin/theme-defaults`](api.md#post-apiadmintheme-defaults) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `builtins` | integer | no |  | Which built-in themes this list has seen: the highest since in Theme.builtIn (static/js/theme.js) when it was saved. Built-in themes added after that join the list the browser shows. Left out: 0, the first ones. |
| `themes` | array of object or null | no |  | 1 to 40 themes. null goes back to the built-in ones. |
| `themes[].accent` | string | yes |  | The main color: what you can press. |
| `themes[].background` | string | no |  | The page. Left out: the mode's own. |
| `themes[].button` | object or null | no |  | How the theme's buttons look. A choice left out is the default (rounded, normal, raised, normal). |
| `themes[].button.case` | string | no | one of `normal`, `upper` |  |
| `themes[].button.depth` | string | no | one of `flat`, `raised`, `glossy` |  |
| `themes[].button.shape` | string | no | one of `square`, `soft`, `rounded`, `pill` |  |
| `themes[].button.weight` | string | no | one of `normal`, `medium`, `bold` |  |
| `themes[].dark` | object or null | no |  | A light theme's colors for dark mode, kept while it is light. Switching the theme to dark swaps them in. A light theme's light (or a dark theme's dark) is dropped. |
| `themes[].dark.accent` | string | yes |  | The main color: what you can press. |
| `themes[].dark.background` | string | no |  | The page. Left out: the mode's own. |
| `themes[].dark.overrides` | map of string | no |  | Worked-out colors replaced by name: text, accent, accentFg, accentText, second, secondFg, secondText, link, navLink, background, surface, nested, chrome, bar (the bar across the top), barText, info, infoBorder, border, rowOdd and rowEven (alternating table rows), and for each button variant V (Secondary, Success, Danger, Warning, Info, Light, Dark) btnV, btnVFg and btnVText. Leaving one out puts the readable color back. |
| `themes[].dark.second` | string | yes |  | Says where you are: active nav item, headings, info. |
| `themes[].dark.surface` | string | no |  | Cards. Left out: the mode's own. |
| `themes[].id` | string | yes |  | Lower-case letters, digits, - and _, up to 32. |
| `themes[].light` | object or null | no |  | A dark theme's colors for light mode, kept while it is dark. Switching the theme to light swaps them in. |
| `themes[].light.accent` | string | yes |  | The main color: what you can press. |
| `themes[].light.background` | string | no |  | The page. Left out: the mode's own. |
| `themes[].light.overrides` | map of string | no |  | Worked-out colors replaced by name: text, accent, accentFg, accentText, second, secondFg, secondText, link, navLink, background, surface, nested, chrome, bar (the bar across the top), barText, info, infoBorder, border, rowOdd and rowEven (alternating table rows), and for each button variant V (Secondary, Success, Danger, Warning, Info, Light, Dark) btnV, btnVFg and btnVText. Leaving one out puts the readable color back. |
| `themes[].light.second` | string | yes |  | Says where you are: active nav item, headings, info. |
| `themes[].light.surface` | string | no |  | Cards. Left out: the mode's own. |
| `themes[].mode` | string | yes | one of `light`, `dark` |  |
| `themes[].name` | string | yes |  | 1 to 60 characters. |
| `themes[].overrides` | map of string | no |  | Worked-out colors replaced by name: text, accent, accentFg, accentText, second, secondFg, secondText, link, navLink, background, surface, nested, chrome, bar (the bar across the top), barText, info, infoBorder, border, rowOdd and rowEven (alternating table rows), and for each button variant V (Secondary, Success, Danger, Warning, Info, Light, Dark) btnV, btnVFg and btnVText. Leaving one out puts the readable color back. |
| `themes[].second` | string | yes |  | Says where you are: active nav item, headings, info. |
| `themes[].surface` | string | no |  | Cards. Left out: the mode's own. |

## admin_set_user_disabled

Switch an account off (disabled: true) or back on (false). Disabling signs it out everywhere and voids its live login link; its API keys stop working while it is off. Reversible. The owner and your own account cannot be disabled.

|  |  |
|---|---|
| Route | [`POST /api/admin/users/{user_id}/disabled`](api.md#post-apiadminusersuser_iddisabled) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `disabled` | boolean | yes |  |  |
| `user_id` | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |

## admin_set_user_disabled_bulk

Runs admin_set_user_disabled once per item: items holds each call's arguments, shared the arguments they have in common (an item's own win). In order; one failing does not stop the rest, and the reply says how each went. At most 100 items.

|  |  |
|---|---|
| Route | [`POST /api/bulk/admin/users/disabled`](api.md#post-apibulkadminusersdisabled) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `items` | array of object | yes |  | One entry per thing to change: its id, and any field that differs from shared. |
| `items[].disabled` | boolean | no |  |  |
| `items[].user_id` | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |
| `shared` | object | no |  | Fields every item gets, unless the item sets its own. |
| `shared.disabled` | boolean | no |  |  |

## admin_set_user_expiry

expires_at is when the account stops working (RFC 3339), or null for never. Once it passes the account counts as disabled: sign-in, its sessions and its keys stop, and housekeeping disables it and revokes its access. A later expiry does not re-enable an account housekeeping already disabled. It must be in the future. The owner's account never expires, nobody sets their own, and only the owner sets an admin's.

|  |  |
|---|---|
| Route | [`POST /api/admin/users/{user_id}/expiry`](api.md#post-apiadminusersuser_idexpiry) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `expires_at` | string (date-time) or null | yes |  | When the account stops working (RFC 3339), or null for never. |
| `user_id` | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |

## admin_set_user_role

Make an account an admin, an ordinary user, or a viewer, who may read but change nothing. Only the owner takes an admin's rights away; the owner is always an admin, and nobody changes their own role. Becoming an admin ends the account's sessions and live login link. Inside an instance, only the owner makes or unmakes an instance_admin, and an instance_admin may take an admin's rights away.

|  |  |
|---|---|
| Route | [`POST /api/admin/users/{user_id}/role`](api.md#post-apiadminusersuser_idrole) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `role` | string | yes | one of `instance_admin`, `admin`, `user`, `viewer` |  |
| `user_id` | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |

## admin_set_user_role_bulk

Runs admin_set_user_role once per item: items holds each call's arguments, shared the arguments they have in common (an item's own win). In order; one failing does not stop the rest, and the reply says how each went. At most 100 items.

|  |  |
|---|---|
| Route | [`POST /api/bulk/admin/users/role`](api.md#post-apibulkadminusersrole) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `items` | array of object | yes |  | One entry per thing to change: its id, and any field that differs from shared. |
| `items[].role` | string | no | one of `instance_admin`, `admin`, `user`, `viewer` |  |
| `items[].user_id` | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |
| `shared` | object | no |  | Fields every item gets, unless the item sets its own. |
| `shared.role` | string | no | one of `instance_admin`, `admin`, `user`, `viewer` |  |

## admin_set_user_theme

Put one theme (the Theme schema) on another account and make it the one it uses. It starts from the list the account sees now (its own, else the defaults, else the built-in ones), replaces the theme with the same id or adds it at the end (at most 40), and saves that as the account's own list. Only the owner does this to an admin, and nobody to the owner.

|  |  |
|---|---|
| Route | [`POST /api/admin/users/{user_id}/theme`](api.md#post-apiadminusersuser_idtheme) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `theme` | object | yes |  | The theme to put on the account and make its pick, in the Theme schema. One with the same id replaces it. |
| `theme.accent` | string | yes |  | The main color: what you can press. |
| `theme.background` | string | no |  | The page. Left out: the mode's own. |
| `theme.button` | object or null | no |  | How the theme's buttons look. A choice left out is the default (rounded, normal, raised, normal). |
| `theme.button.case` | string | no | one of `normal`, `upper` |  |
| `theme.button.depth` | string | no | one of `flat`, `raised`, `glossy` |  |
| `theme.button.shape` | string | no | one of `square`, `soft`, `rounded`, `pill` |  |
| `theme.button.weight` | string | no | one of `normal`, `medium`, `bold` |  |
| `theme.dark` | object or null | no |  | A light theme's colors for dark mode, kept while it is light. Switching the theme to dark swaps them in. A light theme's light (or a dark theme's dark) is dropped. |
| `theme.dark.accent` | string | yes |  | The main color: what you can press. |
| `theme.dark.background` | string | no |  | The page. Left out: the mode's own. |
| `theme.dark.overrides` | map of string | no |  | Worked-out colors replaced by name: text, accent, accentFg, accentText, second, secondFg, secondText, link, navLink, background, surface, nested, chrome, bar (the bar across the top), barText, info, infoBorder, border, rowOdd and rowEven (alternating table rows), and for each button variant V (Secondary, Success, Danger, Warning, Info, Light, Dark) btnV, btnVFg and btnVText. Leaving one out puts the readable color back. |
| `theme.dark.second` | string | yes |  | Says where you are: active nav item, headings, info. |
| `theme.dark.surface` | string | no |  | Cards. Left out: the mode's own. |
| `theme.id` | string | yes |  | Lower-case letters, digits, - and _, up to 32. |
| `theme.light` | object or null | no |  | A dark theme's colors for light mode, kept while it is dark. Switching the theme to light swaps them in. |
| `theme.light.accent` | string | yes |  | The main color: what you can press. |
| `theme.light.background` | string | no |  | The page. Left out: the mode's own. |
| `theme.light.overrides` | map of string | no |  | Worked-out colors replaced by name: text, accent, accentFg, accentText, second, secondFg, secondText, link, navLink, background, surface, nested, chrome, bar (the bar across the top), barText, info, infoBorder, border, rowOdd and rowEven (alternating table rows), and for each button variant V (Secondary, Success, Danger, Warning, Info, Light, Dark) btnV, btnVFg and btnVText. Leaving one out puts the readable color back. |
| `theme.light.second` | string | yes |  | Says where you are: active nav item, headings, info. |
| `theme.light.surface` | string | no |  | Cards. Left out: the mode's own. |
| `theme.mode` | string | yes | one of `light`, `dark` |  |
| `theme.name` | string | yes |  | 1 to 60 characters. |
| `theme.overrides` | map of string | no |  | Worked-out colors replaced by name: text, accent, accentFg, accentText, second, secondFg, secondText, link, navLink, background, surface, nested, chrome, bar (the bar across the top), barText, info, infoBorder, border, rowOdd and rowEven (alternating table rows), and for each button variant V (Secondary, Success, Danger, Warning, Info, Light, Dark) btnV, btnVFg and btnVText. Leaving one out puts the readable color back. |
| `theme.second` | string | yes |  | Says where you are: active nav item, headings, info. |
| `theme.surface` | string | no |  | Cards. Left out: the mode's own. |
| `user_id` | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |

## admin_sources_list

The aircraft sources that take a key, and whether this instance has one for everyone in it. A key itself is never shown.

|  |  |
|---|---|
| Route | [`GET /api/admin/sources`](api.md#get-apiadminsources) |
| Read only | yes |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|

## admin_sources_set_key

Used for everyone in this instance who has no key of their own, in place of the server's. It is stored encrypted and never shown again. An empty key removes it.

|  |  |
|---|---|
| Route | [`POST /api/admin/sources/{name}/key`](api.md#post-apiadminsourcesnamekey) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `key` | string | yes | at most 512 characters | Stored encrypted and never shown again. Empty removes it. |
| `name` | string | yes |  | The source's name, as the list of sources gives it. |

## admin_storage

How many bytes everyone's files use together, and this instance's storage limit (0 for none).

|  |  |
|---|---|
| Route | [`GET /api/admin/storage`](api.md#get-apiadminstorage) |
| Read only | yes |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|

## admin_switch_on_invite_link

Undo admin_revoke_invite_link: anyone still holding the link can use it again. The link then counts as this key's: revoking the key switches it off.

|  |  |
|---|---|
| Route | [`POST /api/admin/invite-links/{link_id}/switch-on`](api.md#post-apiadmininvite-linkslink_idswitch-on) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `link_id` | string | yes |  | The link's id, from GET /api/admin/invite-links (admin_list_invite_links over MCP). |

## admin_switch_on_invite_link_bulk

Runs admin_switch_on_invite_link once per item: items holds each call's arguments, shared the arguments they have in common (an item's own win). In order; one failing does not stop the rest, and the reply says how each went. At most 100 items.

|  |  |
|---|---|
| Route | [`POST /api/bulk/admin/invite-links/switch-on`](api.md#post-apibulkadmininvite-linksswitch-on) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `items` | array of object | yes |  | One entry per thing to change: its id, and any field that differs from shared. |
| `items[].link_id` | string | yes |  | The link's id, from GET /api/admin/invite-links (admin_list_invite_links over MCP). |
| `shared` | object | no |  | Fields every item gets, unless the item sets its own. |

## admin_sync_mirror

Runs the mirror's sync now and answers with it; the sync also runs on its own every 30 seconds or so.

|  |  |
|---|---|
| Route | [`POST /api/admin/mirrors/{mirror_id}/sync`](api.md#post-apiadminmirrorsmirror_idsync) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `mirror_id` | integer | yes | at least 1 | The mirror's id, from GET /api/admin/mirrors (admin_list_mirrors over MCP). |

## aircraft_flight

The airports it goes between, when it took off, about when it will land and the path it has flown, as far as they can be found. Anything not known is null.

|  |  |
|---|---|
| Route | [`GET /api/aircraft/{hex}/flight`](api.md#get-apiaircrafthexflight) |
| Read only | yes |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `hex` | string | yes | at most 16 characters | The aircraft's hex, from GET /api/aircraft (aircraft_list over MCP). |

## aircraft_list

With south, west, north and east: every aircraft in that box, wherever it is, and any other that is on its way to one of your zones. Without: every aircraft near enough to reach one of your switched-on zones, or within 40 nautical miles of where you last said you are, nearest first. Each has its expected path, where that crosses your zones, and the zones it is predicted to pass. Only positions from your sources are used: see GET /api/sources.

|  |  |
|---|---|
| Route | [`GET /api/aircraft`](api.md#get-apiaircraft) |
| Read only | yes |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `east` | number or null | no | -180 to 180 |  |
| `map_id` | string | no | at most 64 characters | One of your maps, from GET /api/saved-maps (saved_maps_list over MCP): plane_alert_ids then says which aircraft its plane alerts pick out. Its zones do not change the answer. |
| `north` | number or null | no | -90 to 90 |  |
| `south` | number or null | no | -90 to 90 | With west, north and east: the part of the map to show, instead of what is around you and your zones. Positions there are then looked for, for 20 seconds after you last asked. |
| `view` | string | no | at most 32 characters | Any word, to tell apart several boxes you are watching at once: up to 3. |
| `west` | number or null | no | -180 to 180 | More than east when the box crosses the 180th meridian. |

## airports_search

The airports a code, name or city could mean, the best match first, to make an alert about one. Up to 8. Helipads are left out.

|  |  |
|---|---|
| Route | [`GET /api/airports`](api.md#get-apiairports) |
| Read only | yes |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `q` | string | no | 2 to 100 characters | A code, or part of a name or city. |

## alert_live

Where the aircraft of one of your alerts is now, if it is still on that flight, wherever that is. Ask every 5 seconds or so to follow it: for 20 seconds after each question it is looked for where it is, not only around your zones. Only for alerts from the last 12 hours.

|  |  |
|---|---|
| Route | [`GET /api/alerts/{id}/live`](api.md#get-apialertsidlive) |
| Read only | yes |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `id` | string | yes | at most 64 characters | The alert's id, from GET /api/alerts (alerts_list over MCP). |
| `since` | string | no | at most 40 characters | Leave out positions up to this moment, as RFC 3339: the at of the last one you have. Without it, those since the alert. |

## alert_replay

Where the aircraft was predicted to go when you were alerted, where it really went, how near it came, and what your zone counted as hearable. Alerts from before flights were recorded have an estimated line at most.

|  |  |
|---|---|
| Route | [`GET /api/alerts/{id}/replay`](api.md#get-apialertsidreplay) |
| Read only | yes |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `id` | string | yes | at most 64 characters | The alert's id, from GET /api/alerts (alerts_list over MCP). |

## alerts_flying

Looks at the aircraft of your alerts from the last 12 hours, the newest 50 of them. Follow one with GET /api/alerts/{id}/live (alert_live over MCP). One that is not listed may still be flying where no receiver hears it.

|  |  |
|---|---|
| Route | [`GET /api/alerts/flying`](api.md#get-apialertsflying) |
| Read only | yes |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|

## alerts_list

Every aircraft you were alerted about, as it was predicted at that moment, newest first. Kept for flyover.history_days.

|  |  |
|---|---|
| Route | [`GET /api/alerts`](api.md#get-apialerts) |
| Read only | yes |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `dir` | string | no | one of `asc`, `desc` | Default asc. |
| `limit` | integer | no | 1 to 1000; default `200` | Rows to return. Default 200. |
| `offset` | integer | no | at least 0 | Rows to skip: the next value of the previous page. |
| `q` | string | no |  | Keep alerts whose aircraft, type, zone or plane alert contains this, in any case. |
| `sort` | string | no | one of `created_at`, `name`, `zone_name`, `altitude_ft`, `distance_m` | Field to sort the whole list by. Newest first without it. |

## cancel_my_login_link

Void your account's live login link without making a new one. Devices it already signed in stay signed in. Answers with removed: 0 or 1.

|  |  |
|---|---|
| Route | [`POST /api/account/login-link/cancel`](api.md#post-apiaccountlogin-linkcancel) |
| Read only | no |
| Destructive | yes |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|

## create_my_login_link

A link that signs your own account in on a browser or another device. An API key may ask only if your account let it, from a browser session (POST /api/keys/{key_id}/sign-in); its link works once, for at most 15 minutes. Only works if this key was allowed to make sign-in links, on the API keys card. Answers with login_url (open it to sign in; it works once, for at most 15 minutes), expires_at and max_uses. Any older link the account could still use stops working; its signed-in devices stay signed in. Revoking or deleting this API key voids the link while it is unused, and signs out every device it signed in.

|  |  |
|---|---|
| Route | [`POST /api/account/login-link`](api.md#post-apiaccountlogin-link) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `expires_in_minutes` | integer or null | no | 0 to 525600 | 0 never expires. Default auth.login_token_ttl_seconds for a link that works once, auth.multi_use_login_token_ttl_seconds otherwise. |
| `max_uses` | integer or null | no | 0 to 1000 | Sign-ins the link allows: 1-1000, or 0 for unlimited. Default 1. |

## elevation_lookup

Feet above sea level, for a zone's elevation_ft. Asks the service in flyover.elevation_url, for a point rounded to about 1 km.

|  |  |
|---|---|
| Route | [`POST /api/elevation`](api.md#post-apielevation) |
| Read only | yes |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `lat` | number | yes |  |  |
| `lon` | number | yes |  |  |

## files_delete

Move one of your files to the bin. It can be restored for ten minutes; after that it is gone. files_restore brings it back.

|  |  |
|---|---|
| Route | [`POST /api/files/{file_id}/delete`](api.md#post-apifilesfile_iddelete) |
| Read only | no |
| Destructive | yes |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `file_id` | string | yes |  | The file's id, from GET /api/files (files_list over MCP). |

## files_delete_bulk

Runs files_delete once per item: items holds each call's arguments, shared the arguments they have in common (an item's own win). In order; one failing does not stop the rest, and the reply says how each went. At most 100 items.

|  |  |
|---|---|
| Route | [`POST /api/bulk/files/delete`](api.md#post-apibulkfilesdelete) |
| Read only | no |
| Destructive | yes |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `items` | array of object | yes |  | One entry per thing to change: its id, and any field that differs from shared. |
| `items[].file_id` | string | yes |  | The file's id, from GET /api/files (files_list over MCP). |
| `shared` | object | no |  | Fields every item gets, unless the item sets its own. |

## files_download_url

The address of one of your files. GET it over HTTP with the same Authorization: Bearer header this MCP connection uses; the bytes do not come through MCP.

|  |  |
|---|---|
| Route | [`GET /api/files/{file_id}/download`](api.md#get-apifilesfile_iddownload) |
| Read only | yes |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `file_id` | string | yes |  | The file's id, from GET /api/files (files_list over MCP). |

## files_finish_upload

Seal an upload once every piece has arrived; the file is then ready to download. Asked again, it answers the same. If pieces are missing it says how many arrived (received).

|  |  |
|---|---|
| Route | [`POST /api/files/{file_id}/finish`](api.md#post-apifilesfile_idfinish) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `file_id` | string | yes |  | The file's id, from GET /api/files (files_list over MCP). |

## files_get

One file: its details, and for an unfinished upload how many pieces have arrived (received), which is where to resume.

|  |  |
|---|---|
| Route | [`GET /api/files/{file_id}`](api.md#get-apifilesfile_id) |
| Read only | yes |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `file_id` | string | yes |  | The file's id, from GET /api/files (files_list over MCP). |

## files_list

Your uploaded files, a page at a time: id, name, type, size, state (always ready: a file still uploading is not listed) and when. next is the offset of the following page, or null on the last one.

|  |  |
|---|---|
| Route | [`GET /api/files`](api.md#get-apifiles) |
| Read only | yes |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `dir` | string | no | one of `asc`, `desc` | Default asc. |
| `limit` | integer | no | 1 to 1000; default `200` | Rows to return. Default 200. |
| `offset` | integer | no | at least 0 | Rows to skip: the next value of the previous page. |
| `q` | string | no |  | Keep files whose name contains this, in any case. |
| `sort` | string | no | one of `name`, `size`, `created_at` | Field to sort the whole list by. Rows without it go last. |

## files_rename

Give one of your files a new name. expect, when given, is the name you think it has now; a rename made meanwhile is refused with the current name.

|  |  |
|---|---|
| Route | [`POST /api/files/{file_id}/rename`](api.md#post-apifilesfile_idrename) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `expect` | string or null | no |  | The name you think it has. Answers 409 if it has another. |
| `file_id` | string | yes |  | The file's id, from GET /api/files (files_list over MCP). |
| `name` | string | yes |  | Cleaned like an upload's name. 1-255 bytes. |

## files_restore

Bring back a file you deleted, while it is still in the bin and your storage quota has room.

|  |  |
|---|---|
| Route | [`POST /api/files/{file_id}/restore`](api.md#post-apifilesfile_idrestore) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `file_id` | string | yes |  | The file's id, from GET /api/files (files_list over MCP). |

## files_restore_bulk

Runs files_restore once per item: items holds each call's arguments, shared the arguments they have in common (an item's own win). In order; one failing does not stop the rest, and the reply says how each went. At most 100 items.

|  |  |
|---|---|
| Route | [`POST /api/bulk/files/restore`](api.md#post-apibulkfilesrestore) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `items` | array of object | yes |  | One entry per thing to change: its id, and any field that differs from shared. |
| `items[].file_id` | string | yes |  | The file's id, from GET /api/files (files_list over MCP). |
| `shared` | object | no |  | Fields every item gets, unless the item sets its own. |

## files_start_upload

Reserve room for a file and get where to send it. The bytes do not go through MCP: POST each piece of chunk_bytes bytes (the last may be shorter), in order from index 0, as the raw body (Content-Type: application/octet-stream) to chunk_url with {index} filled in and the same Authorization: Bearer header this MCP connection uses. curl is a shell recipe that does all of it. Then call files_finish_upload.

|  |  |
|---|---|
| Route | [`POST /api/files`](api.md#post-apifiles) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `name` | string | yes |  |  |
| `size` | integer | yes | at least 0 |  |
| `type` | string | no |  | Shown in the list. Downloads are always application/octet-stream. |

## label_my_session

Give one of your devices a name (at most 80 characters; empty clears it). expect, when given, is the name you think it has now.

|  |  |
|---|---|
| Route | [`POST /api/account/sessions/{session_id}/label`](api.md#post-apiaccountsessionssession_idlabel) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `expect` | string or null | no |  | The name you think it has. Answers 409 if it has another. |
| `label` | string | yes | at most 80 characters | At most 80 characters. |
| `session_id` | string | yes |  | The device's id, from GET /api/account/sessions or GET /api/admin/users/{user_id}/sessions (list_my_sessions or admin_list_user_sessions over MCP). |

## list_my_sessions

Where your account is signed in, a page at a time: id, when it started and was last seen, the browser, and the name you gave it. Through an API key no device is current. next is the offset of the following page, or null on the last one.

|  |  |
|---|---|
| Route | [`GET /api/account/sessions`](api.md#get-apiaccountsessions) |
| Read only | yes |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `limit` | integer | no | 1 to 1000; default `200` | Rows to return. Default 200. |
| `offset` | integer | no | at least 0 | Rows to skip: the next value of the previous page. |

## list_team

People with an active account, a page at a time: id and display name. Use the id wherever another tool asks for a user. next is the offset of the following page, or null on the last one.

|  |  |
|---|---|
| Route | [`GET /api/team`](api.md#get-apiteam) |
| Read only | yes |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `limit` | integer | no | 1 to 1000; default `200` | Rows to return. Default 200. |
| `offset` | integer | no | at least 0 | Rows to skip: the next value of the previous page. |

## location_forget

Forgets where your devices are, or one of them. The follow zones around them wait until you send another position.

|  |  |
|---|---|
| Route | [`POST /api/location/forget`](api.md#post-apilocationforget) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `device_id` | string | no | at most 64 characters | Forget only this device's position. Left out, all of them. |

## location_set

Moves your follow zones here for the next 10 minutes. Only each device's latest position is kept, in memory. Zones whose alert_when is there switch on when it shows you there, and off when it shows you have left. Send it again as you move: the web page does while it is open, and a phone's own automation can with an API key.

|  |  |
|---|---|
| Route | [`POST /api/location`](api.md#post-apilocation) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `accuracy_m` | number or null | no | 0 to 100000000 | How far off the position may be, in meters, if known. One that may be more than 200 m off never says that you got to a zone or left it. |
| `altitude_m` | number or null | no | -500 to 10000 | Your height above sea level in meters, if known. |
| `check_only` | boolean | no |  | Only see whether you got to a zone or left one, for zones whose alert_when is there. The position is not kept, and your follow zones stay where they are. |
| `device_id` | string | no | at most 64 characters | Which of your devices this is: any id it keeps for itself. Zones with the same device_id go around it, and nothing else moves them. |
| `lat` | number | yes |  |  |
| `lon` | number | yes |  |  |

## mint_api_key

Makes an agent key: acts as the same account as the calling key, an hour by default (expires_in_minutes, 1-1440, never past the calling key's expiry), with the calling key's role or a lower one. Use it to call this HTTP API directly, with Authorization: Bearer <credential>, for bulk work, large data or a route that has no MCP tool. It is revoked with the calling key, cannot make agent keys itself, and a key holds at most 5 live ones. Answers the key and its credential (shown only now), the server's base_url, the API reference's address and the address that revokes it.

|  |  |
|---|---|
| Route | [`POST /api/keys/self/mint`](api.md#post-apikeysselfmint) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `expires_in_minutes` | integer or null | no | 1 to 1440 | 1-1440 (24 hours). Default 60. Never later than the calling key's own expiry. |
| `name` | string | no | at most 80 characters | A label for the key list. Default: Agent key. |
| `role` | string | no | one of `admin`, `user`, `viewer` | Default: the calling key's role. May be lower, never higher. |

## my_storage

How many bytes your files use, and your quota (files.quota_bytes_per_user, always above 0).

|  |  |
|---|---|
| Route | [`GET /api/account/storage`](api.md#get-apiaccountstorage) |
| Read only | yes |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|

## notifications_get

Your devices, your units, and whether Pushover and iPB are set up.

|  |  |
|---|---|
| Route | [`GET /api/notifications`](api.md#get-apinotifications) |
| Read only | yes |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|

## notifications_pushover_sounds

For the sound of a zone: the ones uploaded at pushover.net for the app token your alerts are sent with, then Pushover's own.

|  |  |
|---|---|
| Route | [`GET /api/notifications/pushover/sounds`](api.md#get-apinotificationspushoversounds) |
| Read only | yes |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|

## notifications_remove_device

Forgets one of your devices. Alerts can be switched on again from that device.

|  |  |
|---|---|
| Route | [`POST /api/notifications/devices/{device_id}/delete`](api.md#post-apinotificationsdevicesdevice_iddelete) |
| Read only | no |
| Destructive | yes |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `device_id` | string | yes |  | The device's id, from GET /api/notifications (notifications_get over MCP). |

## notifications_set_ipb_key

Where iPB sends your alerts. It is stored encrypted and never shown again.

|  |  |
|---|---|
| Route | [`POST /api/notifications/ipb-key`](api.md#post-apinotificationsipb-key) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `key` | string | yes | at most 200 characters | Your user key or a group key, from iPB. Empty removes it. |

## notifications_set_pushover

Where Pushover sends your alerts. What you send is checked with Pushover first, stored encrypted and never shown again.

|  |  |
|---|---|
| Route | [`POST /api/notifications/pushover`](api.md#post-apinotificationspushover) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `key` | string or null | no | at most 200 characters | Your user key or a group key, from pushover.net. Empty removes it; left out, the saved one stays. |
| `token` | string or null | no | at most 200 characters | An app token of your own, to use in place of the server's. Empty removes it; left out, the saved one stays. |

## notifications_set_units

The units your alerts and the web page are written in.

|  |  |
|---|---|
| Route | [`POST /api/notifications/units`](api.md#post-apinotificationsunits) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `units` | string | yes | one of `us`, `metric` | us is miles and feet, metric is kilometers and meters. |

## notifications_test

Sends to every device you added, to Pushover and to iPB, or only the one named, and says how each one went.

|  |  |
|---|---|
| Route | [`POST /api/notifications/test`](api.md#post-apinotificationstest) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `channel` | string | no | one of `push`, `pushover`, `ipb` | Try only this one. Left out, all of them. |
| `sound` | string | no | at most 64 characters | What Pushover plays for it, as in a zone's sound. |

## notifications_use_everywhere

For every zone you have, or only those named. Says which ones it changed, so that sending those back with the opposite undoes it.

|  |  |
|---|---|
| Route | [`POST /api/notifications/use-everywhere`](api.md#post-apinotificationsuse-everywhere) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `channel` | string | yes | one of `push`, `pushover`, `ipb` |  |
| `on` | boolean | yes |  |  |
| `zone_ids` | array of string | no |  | Only these zones. Left out, all your zones. |

## overhead

For each zone: the aircraft over it or heard there now, and those on their way, each with how near, how high and how loud. Ask about one zone by its name. What has already gone over is in GET /api/passes (passes_list over MCP), and where an aircraft is flying from and to in GET /api/aircraft/{hex}/flight (aircraft_flight over MCP).

|  |  |
|---|---|
| Route | [`GET /api/overhead`](api.md#get-apioverhead) |
| Read only | yes |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `within_m` | number or null | no | 0 to 16100 | Also list in now any aircraft this near the zone's edge, in meters, heard or not. |
| `zone` | string | no | at most 80 characters | A zone's name, part of one, or its id, in any case. All the zones that match are answered about. Without it, every zone that is switched on. |

## passes_list

Every aircraft that went over a zone or was probably heard there, newest first, whether or not you were alerted. One shows up as soon as it is past its nearest point. Ask about one zone by its name. A zone that goes where you go has only the aircraft it alerted about. What is there now is in GET /api/overhead (overhead over MCP).

|  |  |
|---|---|
| Route | [`GET /api/passes`](api.md#get-apipasses) |
| Read only | yes |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `limit` | integer | no | 1 to 1000; default `200` | Rows to return. Default 200. |
| `military` | boolean | no |  | Only military aircraft. |
| `minutes` | integer | no | 0 to 525600 | How far back to look, 60 without it. Nothing is kept longer than flyover.traffic_days. |
| `offset` | integer | no | at least 0 | Rows to skip: the next value of the previous page. |
| `q` | string | no |  | Keep passes whose aircraft, type, kind or registration contains this, in any case. |
| `within_m` | number or null | no | 0 to 16100 | Also list any aircraft that came this near the zone's edge, in meters, heard or not. |
| `zone` | string | no | at most 80 characters | A zone's name, part of one, or its id, in any case. Without it, every zone that is switched on. |

## places_history

What you searched the map for with the service you use now, and what was found. Nobody else can see them, not even through a view link.

|  |  |
|---|---|
| Route | [`GET /api/places/history`](api.md#get-apiplaceshistory) |
| Read only | yes |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|

## places_history_clear

All of them, with every service. They cannot be put back.

|  |  |
|---|---|
| Route | [`POST /api/places/history/clear`](api.md#post-apiplaceshistoryclear) |
| Read only | no |
| Destructive | yes |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|

## places_providers

Every service that can find an address for the map's search, which one you chose, and whose key it uses: yours, else your instance's, else the server's. A key itself is never shown.

|  |  |
|---|---|
| Route | [`GET /api/places/providers`](api.md#get-apiplacesproviders) |
| Read only | yes |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|

## places_resolve

Answers where a suggestion is, and remembers it with your past searches. query is what was typed. Send the suggestion's id, or the suggestion as place when it had none.

|  |  |
|---|---|
| Route | [`POST /api/places/resolve`](api.md#post-apiplacesresolve) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `id` | string | no | at most 400 characters | The suggestion's id, when it had one. |
| `near` | object or null | no |  | Where to prefer places around, such as the middle of the map. It is rounded to about 10 km before a service is told, and Google is not told. |
| `near.lat` | number | yes |  |  |
| `near.lon` | number | yes |  |  |
| `place` | object or null | no |  | The suggestion itself, when it said where it is. |
| `place.center` | object | yes |  |  |
| `place.center.lat` | number | yes |  |  |
| `place.center.lon` | number | yes |  |  |
| `place.label` | string | yes |  | The full name, with the region and country it is in. |
| `place.name` | string | yes |  |  |
| `place.view` | object | yes |  | The part of the map that shows it, in degrees. East can be past 180, or west below -180. |
| `place.view.east` | number | yes |  |  |
| `place.view.north` | number | yes |  |  |
| `place.view.south` | number | yes |  |  |
| `place.view.west` | number | yes |  |  |
| `query` | string | yes | 1 to 200 characters | A country, city, address or landmark. |

## places_search

Where a country, city or address is, for a zone. Asks the service you chose (GET /api/places/providers), unless you searched for the same before, around the same place: then its answer from that time is given.

|  |  |
|---|---|
| Route | [`POST /api/places/search`](api.md#post-apiplacessearch) |
| Read only | yes |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `near` | object or null | no |  | Where to prefer places around, such as the middle of the map. It is rounded to about 10 km before a service is told, and Google is not told. |
| `near.lat` | number | yes |  |  |
| `near.lon` | number | yes |  |  |
| `query` | string | yes | 1 to 200 characters | A country, city, address or landmark. |

## places_set_key

Your searches use it instead of a shared one. It is stored encrypted and never shown again. An empty key removes it.

|  |  |
|---|---|
| Route | [`POST /api/places/providers/{name}/key`](api.md#post-apiplacesprovidersnamekey) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `key` | string | yes | at most 512 characters | Stored encrypted and never shown again. Empty removes it. |
| `name` | string | yes |  | The provider's name, as the list of providers gives it. |

## places_set_provider

Your map's search asks this service from now on. With google your map is Google's too, because its results may not be shown on another. One that needs a key is refused until there is one you can use.

|  |  |
|---|---|
| Route | [`POST /api/places/provider`](api.md#post-apiplacesprovider) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `name` | string | yes | at most 40 characters | The provider's name, from GET /api/places/providers. |

## places_suggest

Like a search, for a query that is not finished. Empty when the service you chose does not allow that, as Nominatim does not. Nothing is remembered until one is picked (POST /api/places/resolve).

|  |  |
|---|---|
| Route | [`POST /api/places/suggest`](api.md#post-apiplacessuggest) |
| Read only | yes |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `near` | object or null | no |  | Where to prefer places around, such as the middle of the map. It is rounded to about 10 km before a service is told, and Google is not told. |
| `near.lat` | number | yes |  |  |
| `near.lon` | number | yes |  |  |
| `query` | string | yes | 1 to 200 characters | A country, city, address or landmark. |

## plane_alerts_create

You are alerted when an aircraft that matches comes within the distance of your zones, whether or not it can be heard there or is heading there. Once for each aircraft, and again only after it was away for 15 minutes. Those already there when you create it are not alerted about. Give at least one of callsigns, types, classes, registrations and military_only, or an airport_id with events: landings and takeoffs there, what comes near it, and airline flights on their way to it.

|  |  |
|---|---|
| Route | [`POST /api/plane-alerts`](api.md#post-apiplane-alerts) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `airport_id` | string | no | at most 16 characters | To be told about an airport in place of your zones: its id, from GET /api/airports (airports_search over MCP). No field has to say which aircraft then: with none, every one counts. |
| `callsigns` | array of string | no |  | Such as JIA5420, or JIA* for an airline. * is any characters and ? any one, in any case. Here, in types and in registrations, any one entry is enough, and every field that has any must match. |
| `classes` | array of string | no |  | Classes of aircraft, such as helicopter or tanker: classes in GET /api/plane-alerts has them all, and icon in GET /api/aircraft is an aircraft's. |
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

## plane_alerts_delete

It can be put back for 10 minutes.

|  |  |
|---|---|
| Route | [`POST /api/plane-alerts/{plane_alert_id}/delete`](api.md#post-apiplane-alertsplane_alert_iddelete) |
| Read only | no |
| Destructive | yes |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `plane_alert_id` | string | yes |  | The plane alert's id, from GET /api/plane-alerts (plane_alerts_list over MCP). |

## plane_alerts_list

The aircraft you chose to hear about, by callsign, type, class or registration, and how many of them are near enough now. Nobody else can see them.

|  |  |
|---|---|
| Route | [`GET /api/plane-alerts`](api.md#get-apiplane-alerts) |
| Read only | yes |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `limit` | integer | no | 1 to 1000; default `200` | Rows to return. Default 200. |
| `offset` | integer | no | at least 0 | Rows to skip: the next value of the previous page. |

## plane_alerts_restore

Undoes a delete from the last 10 minutes.

|  |  |
|---|---|
| Route | [`POST /api/plane-alerts/{plane_alert_id}/restore`](api.md#post-apiplane-alertsplane_alert_idrestore) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `plane_alert_id` | string | yes |  | The plane alert's id, from GET /api/plane-alerts (plane_alerts_list over MCP). |

## plane_alerts_update

Replaces every setting, so send them all.

|  |  |
|---|---|
| Route | [`POST /api/plane-alerts/{plane_alert_id}`](api.md#post-apiplane-alertsplane_alert_id) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `airport_id` | string | no | at most 16 characters | To be told about an airport in place of your zones: its id, from GET /api/airports (airports_search over MCP). No field has to say which aircraft then: with none, every one counts. |
| `callsigns` | array of string | no |  | Such as JIA5420, or JIA* for an airline. * is any characters and ? any one, in any case. Here, in types and in registrations, any one entry is enough, and every field that has any must match. |
| `classes` | array of string | no |  | Classes of aircraft, such as helicopter or tanker: classes in GET /api/plane-alerts has them all, and icon in GET /api/aircraft is an aircraft's. |
| `distance_m` | number | yes | 0 to 402337 | How near it has to come to the edge of the zone, or for near to the airport, in meters: 1609 to 402336 (250 miles). Large distances ask the sources about more sky. |
| `enabled` | boolean | yes |  |  |
| `events` | array of string | no |  | With airport_id, what to tell about, at least one: landing (coming in to land there), takeoff (just took off from there), near (within distance_m of it), inbound (an airline flight whose published route ends there). |
| `ipb` | boolean | yes |  | Send through iPB. |
| `military_only` | boolean | no |  | Only military aircraft. On its own, every one of them. |
| `name` | string | no | at most 80 characters | Left out, it is named after what it matches. |
| `plane_alert_id` | string | yes |  | The plane alert's id, from GET /api/plane-alerts (plane_alerts_list over MCP). |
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

## rename_account

Change your own display name (1-80 characters). expect, when given, is the name you think it has now; if someone changed it meanwhile the rename is refused with the current name, so nothing is overwritten unseen.

|  |  |
|---|---|
| Route | [`POST /api/account/rename`](api.md#post-apiaccountrename) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `display_name` | string | yes | 1 to 80 characters |  |
| `expect` | string or null | no |  |  |

## revoke_my_other_sessions

End every session your account has: through an API key there is no current device to keep, so every browser signs in again. API keys keep working. Answers with how many were removed.

|  |  |
|---|---|
| Route | [`POST /api/account/sessions/revoke-others`](api.md#post-apiaccountsessionsrevoke-others) |
| Read only | no |
| Destructive | yes |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|

## revoke_my_session

End one of your signed-in sessions; that browser has to sign in again.

|  |  |
|---|---|
| Route | [`POST /api/account/sessions/{session_id}/revoke`](api.md#post-apiaccountsessionssession_idrevoke) |
| Read only | no |
| Destructive | yes |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `session_id` | string | yes |  | The device's id, from GET /api/account/sessions or GET /api/admin/users/{user_id}/sessions (list_my_sessions or admin_list_user_sessions over MCP). |

## revoke_my_session_bulk

Runs revoke_my_session once per item: items holds each call's arguments, shared the arguments they have in common (an item's own win). In order; one failing does not stop the rest, and the reply says how each went. At most 100 items.

|  |  |
|---|---|
| Route | [`POST /api/bulk/account/sessions/revoke`](api.md#post-apibulkaccountsessionsrevoke) |
| Read only | no |
| Destructive | yes |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `items` | array of object | yes |  | One entry per thing to change: its id, and any field that differs from shared. |
| `items[].session_id` | string | yes |  | The device's id, from GET /api/account/sessions or GET /api/admin/users/{user_id}/sessions (list_my_sessions or admin_list_user_sessions over MCP). |
| `shared` | object | no |  | Fields every item gets, unless the item sets its own. |

## saved_maps_create

It starts private.

|  |  |
|---|---|
| Route | [`POST /api/saved-maps`](api.md#post-apisaved-maps) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `name` | string | yes | 1 to 80 characters |  |
| `plane_alert_ids` | array of string | no |  | Your plane alerts that are on it, from GET /api/plane-alerts (plane_alerts_list over MCP). |
| `view` | object | yes |  | The part of the world it opens on. West is more than east when it crosses the 180th meridian. |
| `view.east` | number | yes | -180 to 180 |  |
| `view.north` | number | yes | -90 to 90 |  |
| `view.south` | number | yes | -90 to 90 |  |
| `view.west` | number | yes | -180 to 180 |  |
| `zone_ids` | array of string | no |  | Your zones that are on it, from GET /api/zones (zones_list over MCP). A zone can be on several maps. |

## saved_maps_delete

Its zones and plane alerts stay as they are. It can be put back for 10 minutes.

|  |  |
|---|---|
| Route | [`POST /api/saved-maps/{map_id}/delete`](api.md#post-apisaved-mapsmap_iddelete) |
| Read only | no |
| Destructive | yes |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `map_id` | string | yes |  | The map's id, from GET /api/saved-maps (saved_maps_list over MCP). |

## saved_maps_list

Each shows some of your zones and plane alerts. A map changes nothing about what alerts you.

|  |  |
|---|---|
| Route | [`GET /api/saved-maps`](api.md#get-apisaved-maps) |
| Read only | yes |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `limit` | integer | no | 1 to 1000; default `200` | Rows to return. Default 200. |
| `offset` | integer | no | at least 0 | Rows to skip: the next value of the previous page. |

## saved_maps_restore

Undoes a delete from the last 10 minutes. Its address and who can open it are as they were.

|  |  |
|---|---|
| Route | [`POST /api/saved-maps/{map_id}/restore`](api.md#post-apisaved-mapsmap_idrestore) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `map_id` | string | yes |  | The map's id, from GET /api/saved-maps (saved_maps_list over MCP). |

## saved_maps_set_item

The zone or plane alert itself stays as it is, on the map or off it.

|  |  |
|---|---|
| Route | [`POST /api/saved-maps/{map_id}/items`](api.md#post-apisaved-mapsmap_iditems) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `map_id` | string | yes |  | The map's id, from GET /api/saved-maps (saved_maps_list over MCP). |
| `on` | boolean | yes |  | True to put it on the map, false to take it off. |
| `plane_alert_id` | string | no | at most 64 characters | One of your plane alerts. |
| `zone_id` | string | no | at most 64 characters | One of your zones. Give this or plane_alert_id. |

## saved_maps_share

Whoever opens it can look and change nothing. They see the names and places of its zones, so a zone named after an address shows it.

|  |  |
|---|---|
| Route | [`POST /api/saved-maps/{map_id}/link`](api.md#post-apisaved-mapsmap_idlink) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `access` | string | yes | one of `private`, `signed_in`, `anyone` | Who can open it besides you, and never change it. They see the names and places of the zones on it, except those that follow you, and the aircraft there. They are never told whose map it is or how you are alerted. |
| `ending` | string or null | no | at most 40 characters | The end of its address: 3-40 lowercase letters, digits and dashes, or empty for a new random one. A simple one can be guessed. Left out, it stays. The address it had stops working at once. |
| `map_id` | string | yes |  | The map's id, from GET /api/saved-maps (saved_maps_list over MCP). |

## saved_maps_update

Replaces its name, its view and both lists, so send them all.

|  |  |
|---|---|
| Route | [`POST /api/saved-maps/{map_id}`](api.md#post-apisaved-mapsmap_id) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `map_id` | string | yes |  | The map's id, from GET /api/saved-maps (saved_maps_list over MCP). |
| `name` | string | yes | 1 to 80 characters |  |
| `plane_alert_ids` | array of string | no |  | Your plane alerts that are on it, from GET /api/plane-alerts (plane_alerts_list over MCP). |
| `view` | object | yes |  | The part of the world it opens on. West is more than east when it crosses the 180th meridian. |
| `view.east` | number | yes | -180 to 180 |  |
| `view.north` | number | yes | -90 to 90 |  |
| `view.south` | number | yes | -90 to 90 |  |
| `view.west` | number | yes | -180 to 180 |  |
| `zone_ids` | array of string | no |  | Your zones that are on it, from GET /api/zones (zones_list over MCP). A zone can be on several maps. |

## set_shortcuts

Replace your changed keyboard shortcuts: action name to binding, such as "search": "Mod+K" (Mod is Cmd on a Mac, Ctrl elsewhere). Send the whole set; an empty binding switches a key off, and {} puts every key back to its default. whoami shows the current set.

|  |  |
|---|---|
| Route | [`POST /api/account/shortcuts`](api.md#post-apiaccountshortcuts) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `shortcuts` | map of string | yes |  | Action name to binding, such as "search": "Mod+K". Mod is Cmd on a Mac and Ctrl elsewhere. Only changed shortcuts are listed; an empty binding switches that key off. Replaces the whole set; {} puts every key back to its default. |

## set_theme

Switch to another theme from your list (or the defaults), by its id.

|  |  |
|---|---|
| Route | [`POST /api/account/theme`](api.md#post-apiaccounttheme) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `theme_id` | string | yes |  | A theme's id. Empty for the first in the list. |

## set_themes

Replace your whole list of color themes (1 to 40) and pick the one you use. themes: null goes back to following the app's defaults. A theme is the Theme schema in the API reference (config/api.json): id, name, mode light|dark, accent, second, and optional colors as #rrggbb. whoami shows the current list.

|  |  |
|---|---|
| Route | [`POST /api/account/themes`](api.md#post-apiaccountthemes) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `builtins` | integer | no |  | Which built-in themes this list has seen: the highest since in Theme.builtIn (static/js/theme.js) when it was saved. Built-in themes added after that join the list the browser shows. Left out: 0, the first ones. |
| `theme_id` | string | no |  | The theme you use. |
| `themes` | array of object or null | no |  | Your whole list, 1 to 40 themes. null goes back to following the app's defaults. |
| `themes[].accent` | string | yes |  | The main color: what you can press. |
| `themes[].background` | string | no |  | The page. Left out: the mode's own. |
| `themes[].button` | object or null | no |  | How the theme's buttons look. A choice left out is the default (rounded, normal, raised, normal). |
| `themes[].button.case` | string | no | one of `normal`, `upper` |  |
| `themes[].button.depth` | string | no | one of `flat`, `raised`, `glossy` |  |
| `themes[].button.shape` | string | no | one of `square`, `soft`, `rounded`, `pill` |  |
| `themes[].button.weight` | string | no | one of `normal`, `medium`, `bold` |  |
| `themes[].dark` | object or null | no |  | A light theme's colors for dark mode, kept while it is light. Switching the theme to dark swaps them in. A light theme's light (or a dark theme's dark) is dropped. |
| `themes[].dark.accent` | string | yes |  | The main color: what you can press. |
| `themes[].dark.background` | string | no |  | The page. Left out: the mode's own. |
| `themes[].dark.overrides` | map of string | no |  | Worked-out colors replaced by name: text, accent, accentFg, accentText, second, secondFg, secondText, link, navLink, background, surface, nested, chrome, bar (the bar across the top), barText, info, infoBorder, border, rowOdd and rowEven (alternating table rows), and for each button variant V (Secondary, Success, Danger, Warning, Info, Light, Dark) btnV, btnVFg and btnVText. Leaving one out puts the readable color back. |
| `themes[].dark.second` | string | yes |  | Says where you are: active nav item, headings, info. |
| `themes[].dark.surface` | string | no |  | Cards. Left out: the mode's own. |
| `themes[].id` | string | yes |  | Lower-case letters, digits, - and _, up to 32. |
| `themes[].light` | object or null | no |  | A dark theme's colors for light mode, kept while it is dark. Switching the theme to light swaps them in. |
| `themes[].light.accent` | string | yes |  | The main color: what you can press. |
| `themes[].light.background` | string | no |  | The page. Left out: the mode's own. |
| `themes[].light.overrides` | map of string | no |  | Worked-out colors replaced by name: text, accent, accentFg, accentText, second, secondFg, secondText, link, navLink, background, surface, nested, chrome, bar (the bar across the top), barText, info, infoBorder, border, rowOdd and rowEven (alternating table rows), and for each button variant V (Secondary, Success, Danger, Warning, Info, Light, Dark) btnV, btnVFg and btnVText. Leaving one out puts the readable color back. |
| `themes[].light.second` | string | yes |  | Says where you are: active nav item, headings, info. |
| `themes[].light.surface` | string | no |  | Cards. Left out: the mode's own. |
| `themes[].mode` | string | yes | one of `light`, `dark` |  |
| `themes[].name` | string | yes |  | 1 to 60 characters. |
| `themes[].overrides` | map of string | no |  | Worked-out colors replaced by name: text, accent, accentFg, accentText, second, secondFg, secondText, link, navLink, background, surface, nested, chrome, bar (the bar across the top), barText, info, infoBorder, border, rowOdd and rowEven (alternating table rows), and for each button variant V (Secondary, Success, Danger, Warning, Info, Light, Dark) btnV, btnVFg and btnVText. Leaving one out puts the readable color back. |
| `themes[].second` | string | yes |  | Says where you are: active nav item, headings, info. |
| `themes[].surface` | string | no |  | Cards. Left out: the mode's own. |

## shared_maps_copy

You get a private map with zones in the same places, switched off, with the usual settings. Plane alerts are not copied.

|  |  |
|---|---|
| Route | [`POST /api/shared-maps/{ending}/copy`](api.md#post-apishared-mapsendingcopy) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `ending` | string | yes | at most 40 characters | The end of the map's address. |

## sources_list

Every aircraft source, whether you chose it, and whose key is used for you: yours, else your instance's, else the server's. A key itself is never shown.

|  |  |
|---|---|
| Route | [`GET /api/sources`](api.md#get-apisources) |
| Read only | yes |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|

## sources_set_enabled

Any number can be chosen; the freshest position of each aircraft is used. This changes nothing for anyone else, and a source the server's owner switched off stays off. Refused when it would leave you with no source and no shared positions.

|  |  |
|---|---|
| Route | [`POST /api/sources/{name}/enabled`](api.md#post-apisourcesnameenabled) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `enabled` | boolean | yes |  |  |
| `name` | string | yes |  | The source's name, as the list of sources gives it. |

## sources_set_key

Your zones are then asked about with your key instead of a shared one. It is stored encrypted and never shown again. An empty key removes it, and the shared one is used again if there is one.

|  |  |
|---|---|
| Route | [`POST /api/sources/{name}/key`](api.md#post-apisourcesnamekey) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `key` | string | yes | at most 512 characters | Stored encrypted and never shown again. Empty removes it. |
| `name` | string | yes |  | The source's name, as the list of sources gives it. |

## sources_set_shared

On, as it is at first, you also see positions from sources you did not choose, when they were asked for someone else on this server. Off, your map and your alerts use only the sources you chose.

|  |  |
|---|---|
| Route | [`POST /api/sources/shared`](api.md#post-apisourcesshared) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `enabled` | boolean | yes |  |  |

## whoami

The account this API key belongs to, the role it acts with (role -- never higher than the key's own scope), and the account's own role.

|  |  |
|---|---|
| Route | [`GET /api/me`](api.md#get-apime) |
| Read only | yes |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|

## zone_analysis

Learned from every aircraft that came near the zone while it was watched: the busy hours, the most seen types, callsigns and aircraft, and the flights that keep coming at about the same time, with when each is expected next. Rates are for the time watched, so hours the zone was off do not count as quiet. Moving the zone starts it over.

|  |  |
|---|---|
| Route | [`GET /api/zones/{zone_id}/analysis`](api.md#get-apizoneszone_idanalysis) |
| Read only | yes |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `days` | integer | no | 0 to 365 | How many days back to look, 30 without it. Nothing is kept longer than flyover.traffic_days. |
| `time_zone` | string | no | at most 64 characters | Whose clock the hours and weekdays go by, such as America/New_York. UTC without it. |
| `within_m` | number or null | no | 0 to 16100 | How close to the zone's edge an aircraft must have come to count, in meters: 0 is over the zone, and 5000 without it. |
| `zone_id` | string | yes |  | The zone's id, from GET /api/zones (zones_list over MCP). |

## zones_create

Watch a place: you are alerted before an aircraft passes over it, or close enough to hear.

|  |  |
|---|---|
| Route | [`POST /api/zones`](api.md#post-apizones) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `alert_when` | string or null | no | one of `any`, `times`, `started`, `there` | When it alerts. any: any time, which a new one that leaves it out does. times: only for aircraft that reach it in one of windows. started: only while a watch from POST /api/zones/{zone_id}/watch (zones_watch over MCP) is running. there: only while you are there, going by POST /api/location; not for follow zones. Left out of a change, this, windows, watch_minutes and the there_ fields stay as they were. Changing it ends a running watch. |
| `center` | object or null | no |  | The middle of a circle. |
| `center.lat` | number | yes |  |  |
| `center.lon` | number | yes |  |  |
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

## zones_delete

It can be put back for 10 minutes.

|  |  |
|---|---|
| Route | [`POST /api/zones/{zone_id}/delete`](api.md#post-apizoneszone_iddelete) |
| Read only | no |
| Destructive | yes |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `zone_id` | string | yes |  | The zone's id, from GET /api/zones (zones_list over MCP). |

## zones_hearable

The outline around each of your zones inside which that kind of aircraft, at that height, is estimated to be loud enough to count. The lower it flies, the wider it is.

|  |  |
|---|---|
| Route | [`GET /api/zones/hearable`](api.md#get-apizoneshearable) |
| Read only | yes |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `altitude_ft` | number | no | -1500 to 100000 | Its height above sea level. |
| `civilian` | boolean | no |  | True for an aircraft that is not military: zones that only count military ones are then left out. |
| `hex` | string | no | at most 16 characters | The aircraft's hex, for a real one: zones whose filter leaves it out are then left out. |
| `kind` | string | no | one of `fighter`, `military_heavy`, `heavy`, `airliner`, `regional`, `business_jet`, `turboprop`, `helicopter`, `piston`, `quiet` | What the aircraft sounds like: kind in GET /api/aircraft (aircraft_list over MCP). |
| `typical` | boolean | no |  | True for an example and not a real aircraft: a zone with a lower height limit is then measured at that limit, not left out. |

## zones_hearable_preview

Like GET /api/zones/hearable, for settings that are still being chosen. Nothing is saved.

|  |  |
|---|---|
| Route | [`POST /api/zones/hearable/preview`](api.md#post-apizoneshearablepreview) |
| Read only | yes |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `altitude_ft` | number | no | -1500 to 100000 | Its height above sea level. |
| `center` | object | no |  | The middle of a circle. |
| `center.lat` | number | yes |  |  |
| `center.lon` | number | yes |  |  |
| `civilian` | boolean | no |  | True for an aircraft that is not military: zones that only count military ones are then left out. |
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
| `hex` | string | no | at most 16 characters | The aircraft's hex, for a real one: zones whose filter leaves it out are then left out. |
| `ignore_height` | boolean | no |  | As for POST /api/zones. |
| `kind` | string | no | one of `fighter`, `military_heavy`, `heavy`, `airliner`, `regional`, `business_jet`, `turboprop`, `helicopter`, `piston`, `quiet` | What the aircraft sounds like: kind in GET /api/aircraft (aircraft_list over MCP). |
| `max_altitude_ft` | number | no | 0 to 100000 | Above sea level. 0 is no limit. |
| `mode` | string | yes | one of `hearing`, `overhead`, `military` |  |
| `points` | array of object | no |  |  |
| `points[].lat` | number | yes |  |  |
| `points[].lon` | number | yes |  |  |
| `radius_m` | number | no | 0 to 80000 |  |
| `sensitivity` | integer or null | no | 1 to 5 | As for POST /api/zones. |
| `shape` | string | yes | one of `circle`, `polygon`, `follow` | As for POST /api/zones. |
| `typical` | boolean | no |  | True for an example and not a real aircraft: a zone with a lower height limit is then measured at that limit, not left out. |

## zones_leave

For a zone whose alert_when is there: it stops alerting, and your follow zones carry on, as if a position had shown you leaving. While positions still come from inside, it stays off until they have shown you leave and come back.

|  |  |
|---|---|
| Route | [`POST /api/zones/{zone_id}/leave`](api.md#post-apizoneszone_idleave) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `zone_id` | string | yes |  | The zone's id, from GET /api/zones (zones_list over MCP). |

## zones_list

The places you watch, by name, and where you last said you were. Nobody else can see them.

|  |  |
|---|---|
| Route | [`GET /api/zones`](api.md#get-apizones) |
| Read only | yes |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `limit` | integer | no | 1 to 1000; default `200` | Rows to return. Default 200. |
| `offset` | integer | no | at least 0 | Rows to skip: the next value of the previous page. |

## zones_restore

Undoes a delete from the last 10 minutes.

|  |  |
|---|---|
| Route | [`POST /api/zones/{zone_id}/restore`](api.md#post-apizoneszone_idrestore) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `zone_id` | string | yes |  | The zone's id, from GET /api/zones (zones_list over MCP). |

## zones_switch

After that long it goes back by itself to what it would have been: a zone that is on until five and is turned off for half an hour comes back on, and still goes off at five. A zone whose alert_when is times or started alerts about everything while it is turned on this way, in quiet hours too. switch_at says when it goes back; for started, watch_until does.

|  |  |
|---|---|
| Route | [`POST /api/zones/{zone_id}/switch`](api.md#post-apizoneszone_idswitch) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `enabled` | boolean | yes |  | true turns it on for that long, false off. |
| `minutes` | integer | yes | 1 to 525600 | How long from now, up to 365 days. |
| `zone_id` | string | yes |  | The zone's id, from GET /api/zones (zones_list over MCP). |

## zones_update

Replaces every setting of the zone, so send them all. Left out, the hearing level, steady_only and the two numbers that go with it, military_overhead, ignore_height, filter, pushover, urgency, sound, alert_when and device_id stay as they were.

|  |  |
|---|---|
| Route | [`POST /api/zones/{zone_id}`](api.md#post-apizoneszone_id) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `alert_when` | string or null | no | one of `any`, `times`, `started`, `there` | When it alerts. any: any time, which a new one that leaves it out does. times: only for aircraft that reach it in one of windows. started: only while a watch from POST /api/zones/{zone_id}/watch (zones_watch over MCP) is running. there: only while you are there, going by POST /api/location; not for follow zones. Left out of a change, this, windows, watch_minutes and the there_ fields stay as they were. Changing it ends a running watch. |
| `center` | object or null | no |  | The middle of a circle. |
| `center.lat` | number | yes |  |  |
| `center.lon` | number | yes |  |  |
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
| `zone_id` | string | yes |  | The zone's id, from GET /api/zones (zones_list over MCP). |

## zones_watch

For that long, the zone alerts about every aircraft that reaches it, whatever its alert_when says, and in quiet hours. Then it goes back to its settings by itself. A zone that is switched off stays off. The server does the watching: no page needs to stay open, except for a zone that follows you. Starting again replaces the time that was left.

|  |  |
|---|---|
| Route | [`POST /api/zones/{zone_id}/watch`](api.md#post-apizoneszone_idwatch) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `minutes` | integer | yes | 0 to 525600 | How long to watch from now, up to 365 days. 0 stops. |
| `zone_id` | string | yes |  | The zone's id, from GET /api/zones (zones_list over MCP). |

## HTTP only

Routes an API key may call that have no tool, and why.

| Route | Why |
|---|---|
| [`GET /api/admin/users/{user_id}/keys`](api.md#get-apiadminusersuser_idkeys) | Manages API keys, which no MCP tool does. |
| [`GET /api/api.json`](api.md#get-apiapijson) | The API reference itself; GET /api/mcp.json is the MCP one. |
| [`GET /api/api.md`](api.md#get-apiapimd) | The API reference itself, for people; GET /api/api.json is the same as JSON. |
| [`GET /api/mcp.json`](api.md#get-apimcpjson) | The MCP reference itself; tools/list gives the same list. |
| [`GET /api/mcp.md`](api.md#get-apimcpmd) | The MCP reference itself, for people; tools/list gives the same list. |
| [`GET /api/owner/instances`](api.md#get-apiownerinstances) | For ProjectPortal's control key, which calls the HTTP API; an MCP connection works inside one instance. |
| [`GET /metrics`](api.md#get-metrics) | Scraped by Prometheus over HTTP. |
| [`POST /api/admin/keys/{key_id}/revoke`](api.md#post-apiadminkeyskey_idrevoke) | Manages API keys, which no MCP tool does. |
| [`POST /api/admin/users/{user_id}/export`](api.md#post-apiadminusersuser_idexport) | a transfer bundle is a binary stream |
| [`POST /api/admin/users/{user_id}/import`](api.md#post-apiadminusersuser_idimport) | a transfer bundle is a binary stream |
| [`POST /api/admin/users/{user_id}/keys`](api.md#post-apiadminusersuser_idkeys) | Makes an API key, which no MCP tool does. |
| [`POST /api/files/{file_id}/chunks/{index}`](api.md#post-apifilesfile_idchunksindex) | File bytes: MCP messages are JSON, and clients cap their size. files_start_upload says where to send each piece, with the same key. |
| [`POST /api/keys/self/revoke`](api.md#post-apikeysselfrevoke) | Revokes the calling key: over MCP it would end the connection's own key. |
| [`POST /api/keys/self/rotate`](api.md#post-apikeysselfrotate) | Makes an API key's credential, which no MCP tool does. |
| [`POST /api/logout`](api.md#post-apilogout) | Ends a browser session; a key has none to end. |
| [`POST /api/logs/events`](api.md#post-apilogsevents) | The browser's own activity reports (track.js), not an action. |
| [`POST /api/owner/instances`](api.md#post-apiownerinstances) | For ProjectPortal's control key, which calls the HTTP API; an MCP connection works inside one instance. |
| [`POST /api/owner/instances/{iid}/admins`](api.md#post-apiownerinstancesiidadmins) | For ProjectPortal's control key, which calls the HTTP API; an MCP connection works inside one instance. |
| [`POST /api/owner/instances/{iid}/rename`](api.md#post-apiownerinstancesiidrename) | For ProjectPortal's control key, which calls the HTTP API; an MCP connection works inside one instance. |
| [`POST /api/owner/instances/{iid}/users/{user_id}/move`](api.md#post-apiownerinstancesiidusersuser_idmove) | For ProjectPortal's control key, which calls the HTTP API; an MCP connection works inside one instance. |
| [`POST /api/portal/owner-login-link`](api.md#post-apiportalowner-login-link) | ProjectPortal's own call: a way in as the owner is never an agent's tool. |
| [`POST /mcp`](api.md#post-mcp) | The MCP endpoint itself. |
