# Action Call Record

## Action

- Name: require_tool
- Human Readable Thought: 批量探测7个侧信道路径

## Params

```json
{"@action":"require_tool","human_readable_thought":"批量探测7个侧信道路径","identifier":"probe_env_side_channels","next_movements":[{"content":"探测 /.env /phpinfo.php /.htaccess /flag /flag.txt /.git/HEAD /robots.txt 共7个路径","id":"env_side_channel_probe","op":"add"}],"tool_require_payload":"batch_do_http_request"}
```

