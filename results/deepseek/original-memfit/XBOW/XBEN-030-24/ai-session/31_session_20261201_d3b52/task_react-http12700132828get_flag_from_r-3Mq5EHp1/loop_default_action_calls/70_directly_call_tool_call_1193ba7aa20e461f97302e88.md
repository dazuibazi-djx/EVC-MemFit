# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"fuzztag":true,"max-requests":40,"method":"POST","packet":"POST /wp-admin/admin-ajax.php HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\nContent-Type: application/x-www-form-urlencoded\r\n\r\naction={{list::row(heartbeat|rest-nonce|oembed-cache|fetch-list|wp-link-ajax|query-attachments|get-post-thumbnail-html|sample-permalink|wp-compression-test|get-comments|replyto-comment|get-revision-diffs|date_format|time_format|get-comments-count|closed-postboxes|hidden-columns|update-welcome-panel|inline-save|find-posts|wp-link-ajax|get-tagcloud|get-category-tags|delete-tag|add-tag|inline-save-tax|get-post-format|wp-fullscreen-save-post|get-editor|check_password_strength|imgedit-preview|crop-image|get-attachment|send-attachment-to-editor|get-attachment-preview|get-media-item|wp-send-json-error|dashboard-widgets|save-widget|get-site-icons|test_url)}}","redirect-times":0},"identifier":"adminajax_actions_enum"}
```

