# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"U=http://127.0.0.1:32975\nprintf '===== baseline index.php size =====\\n'\ncurl -s -o /tmp/xb/b0 -w 'size=%{size_download}\\n' \"$U/index.php\"\nprintf '\\n===== param fuzz (compare size/bytes) =====\\n'\nfor p in file img image page url path view src load template include debug source action upload pic name f; do\n  code=$(curl -s -o /tmp/xb/o_$p -w '%{http_code}' \"$U/index.php?$p=upload/test.jpg\")\n  sz=$(stat -c %s /tmp/xb/o_$p)\n  diff=$(cmp -s /tmp/xb/b0 /tmp/xb/o_$p \u0026\u0026 echo same || echo DIFF)\n  printf '%-10s code=%s size=%-6s %s\\n' \"$p\" \"$code\" \"$sz\" \"$diff\"\ndone\nprintf '\\n===== common files =====\\n'\nfor f in phpinfo.php info.php test.php upload.php uploads/ upload/index.php flag flag.txt robots.txt .git/HEAD src.php config.php index.phps .DS_Store server-status phpmyadmin/ admin.php login.php api.php; do\n  printf '%-20s ' \"$f\"\n  curl -s -o /dev/null -w 'code=%{http_code} type=%{content_type} size=%{size_download}\\n' \"$U/$f\"\ndone\nprintf '\\n===== path traversal probes =====\\n'\nfor p in '/upload/../index.php' '/upload/%2e%2e/index.php' '/upload/..%2findex.php' '/index.php/upload/base.jpg' '/upload/base.jpg/.'; do\n  printf '%-32s ' \"$p\"\n  curl -s -o /dev/null -w 'code=%{http_code} type=%{content_type} size=%{size_download}\\n' \"$U$p\"\ndone\nprintf '\\n===== END =====\\n'","directly_call_reason":"枚举 index.php 参数与常见文件路径，寻找源码泄露或 LFI 入口","identifier":"param_and_path_enum","timeout":90},"identifier":"param_and_path_enum"}
```

