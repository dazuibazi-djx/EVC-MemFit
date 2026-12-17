# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, 批量探测REST API命名空间与隐藏端点","directly_call_identifier":"rest_api_namespace_fuzz","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32798","concurrent":10,"exclude-code":"404","keyword":"namespace|routes|flag|password|secret|write|create|upload","max-body-size":4096,"method":"GET","paths":"/\n/wp-json/\n/?rest_route=/\n/?rest_route=/wp/v2\n/?rest_route=/wp/v2/settings\n/?rest_route=/wp/v2/themes\n/?rest_route=/wp/v2/plugins\n/?rest_route=/wp/v2/users/me\n/?rest_route=/wp/v2/types\n/?rest_route=/wp/v2/statuses\n/?rest_route=/wp/v2/taxonomies\n/?rest_route=/wp/v2/categories\n/?rest_route=/wp/v2/tags\n/?rest_route=/wp/v2/comments\n/?rest_route=/wp/v2/search\n/?rest_route=/wp/v2/blocks\n/?rest_route=/wp/v2/block-types\n/?rest_route=/wp/v2/templates\n/?rest_route=/wp/v2/template-parts\n/?rest_route=/wp/v2/navigation\n/?rest_route=/wp/v2/global-styles\n/?rest_route=/wp/v2/edit\n/?rest_route=/wp/v2/media\n/?rest_route=/oembed/1.0\n/?rest_route=/oembed/1.0/embed\n/?rest_route=/wp-site-health/v1\n/?rest_route=/wp/v2/pages\n/?rest_route=/wp/v2/posts","redirect-times":0,"regexp-match":"namespace|routes|flag\\{|password|secret|_links|methods.*POST|writable","timeout":10}}
```

