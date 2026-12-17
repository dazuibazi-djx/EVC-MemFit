# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~15s, 枚举REST API/oEmbed/feed/sitemap查找FLAG","directly_call_identifier":"enum_wp_content_leak","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":20},"next_movements":[{"content":"通过REST API /wp/v2/posts、/pages、/media搜索flag关键字并遍历全部内容","id":"enum_rest_posts_pages_media","op":"add"},{"content":"检查oEmbed、RSS feed及sitemap.xml中是否嵌入FLAG或敏感路径","id":"check_oembed_feed_sitemap","op":"add"},{"content":"搜索文章自定义字段/meta数据中是否存在flag相关键值","id":"search_custom_fields_meta","op":"add"}]}
```

