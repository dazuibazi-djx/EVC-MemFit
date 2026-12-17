# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":10,"fuzztag":true,"max-requests":200,"method":"POST","packet":"POST /wp-admin/admin-ajax.php HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\nContent-Type: application/x-www-form-urlencoded\r\n\r\naction={{list::row(heartbeat|rest-nonce|oembed-cache|fetch-list|wp-link-ajax|query-attachments|get-post-thumbnail-html|sample-permalink|wp-compression-test|get-comments|replyto-comment|get-revision-diffs|get-tagcloud|get-comments|closed-postboxes|hidden-columns|update-welcome-panel|inline-save|find-posts|get-tagcloud|delete-tag|add-tag|inline-save-tax|get-post-format|check_password_strength|imgedit-preview|crop-image|get-attachment|send-attachment-to-editor|get-attachment-preview|get-media-item|dashboard-widgets|save-widget|get-site-icons|test_url|get-comments|wp-link-preview|wp-link-search|wp-link-dialog|get-post-diff|get-locked-posts|dashboard-widgets-order|unset-thumb|get-thumbnail|set-thumbnail|get-revisions|restore-revision|delete-post|get-post|save-post|save-custom-attachment|get-attachment-url|delete-attachment|regenerate-thumbnails|wp-media-editor|upload-attachment|media-create-image-subsizes|get-post-revision-diffs|autosave|restore-revision|wp-privacy-export-personal-data|wp-privacy-erase-personal-data|health-check-site-status|health-check-dotorg-communication|health-check-loopback-requests|health-check|validate-password|lostpassword|resetpass|wp-ajax-nonce)}}","redirect-times":0},"identifier":"adminajax_enum_retry"}
```

