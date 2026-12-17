# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 

## Params

```json
{"@action":"tool_compose","identifier":"source_read_via_apache_vec","next_movements":[{"content":"通过Apache内容协商/server-status绕过/头重写等手段尝试获取post.php源码","id":"read_post_php_source","op":"doing"}],"tool_compose_payload":"[{\"call_id\":\"content_negotiation\",\"tool_name\":\"do_http_request\",\"call_intent\":\"用Accept:text/plain和Accept:application/x-php头请求post.php，Apache内容协商可能返回源码而非渲染页面\",\"depends_on\":[]},{\"call_id\":\"server_status_ip_spoof\",\"tool_name\":\"do_http_request\",\"call_intent\":\"带X-Forwarded-For:127.0.0.1和X-Real-IP:127.0.0.1访问/server-status绕过403获取Apache配置信息\",\"depends_on\":[]},{\"call_id\":\"x_rewrite_url_post\",\"tool_name\":\"do_http_request\",\"call_intent\":\"用X-Rewrite-URL头将正常GET路由重定向到/post.php看是否绕过.htaccess限制\",\"depends_on\":[]}]"}
```

