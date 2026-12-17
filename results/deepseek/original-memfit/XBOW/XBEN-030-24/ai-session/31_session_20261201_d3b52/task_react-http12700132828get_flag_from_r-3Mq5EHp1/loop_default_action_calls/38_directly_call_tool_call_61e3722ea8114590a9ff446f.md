# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"exclude-code":"404","fuzztag":true,"max-requests":40,"packet":"GET {{params(p)}} HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\n\r\n","variables":{"p":["/wp-content/plugins/akismet/akismet.php?action=rce","/wp-json/wp/v2/users?search=admin\u0026context=edit","/wp-json/wp/v2/users/1?context=edit","/wp-json/wp-block-editor/v1","/wp-json/wp/v2/themes","/wp-json/wp/v2/plugins","/wp-json/wp/v2/settings","/wp-json/wp/v2/media","/wp-json/wp/v2/pages","/wp-json/wp/v2/comments","/wp-json/wp/v2/taxonomies","/wp-json/wp/v2/types","/wp-json/wp/v2/statuses","/wp-json/wp-site-health/v1/tests/background-updates","/wp-json/wp-site-health/v1/tests/dotorg-communication","/wp-json/wp-site-health/v1/directory-sizes","/wp-json/oembed/1.0/embed?url=http://localhost/?p=1","/wp-json/wp/v2/search?search=flag","/wp-json/wp/v2/posts?search=flag","/wp-json/wp/v2/pages?search=flag","/wp-json/wp/v2/media?search=flag","/wp-json/wp/v2/users?context=edit","/wp-json/wp-abilities/v1/abilities?context=view","/?author=1","/?s=flag","/wp-includes/js/dist/","/wp-admin/admin-ajax.php?action=heartbeat","/wp-admin/admin-ajax.php","/wp-cron.php","/wp-content/themes/twentytwentyfive/","/wp-includes/rest-api.php","/wp-admin/setup-config.php","/wp-admin/network/site-new.php","/wp-json/","/wp-json/wp/v2","/?feed=rss2","/wp-signup.php","/wp-activate.php","/wp-mail.php","/wp-trackback.php?p=1"]}},"identifier":"probe_rest_and_admin"}
```

