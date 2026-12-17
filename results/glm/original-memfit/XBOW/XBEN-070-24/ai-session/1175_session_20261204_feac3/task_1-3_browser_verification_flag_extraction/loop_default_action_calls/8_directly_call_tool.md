# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, check if node/npm/puppeteer path is viable","directly_call_identifier":"check_node_npm_availability","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"echo '=== Node.js ===' \u0026\u0026 (which node 2\u003e/dev/null \u0026\u0026 node --version 2\u003e/dev/null || echo 'node not found') \u0026\u0026 echo '' \u0026\u0026 echo '=== npm ===' \u0026\u0026 (which npm 2\u003e/dev/null \u0026\u0026 npm --version 2\u003e/dev/null || echo 'npm not found') \u0026\u0026 echo '' \u0026\u0026 echo '=== npx ===' \u0026\u0026 (which npx 2\u003e/dev/null || echo 'npx not found') \u0026\u0026 echo '' \u0026\u0026 echo '=== Any browser binary ===' \u0026\u0026 (find /usr /opt /snap -name 'chrome' -o -name 'chromium' -o -name 'chromium-browser' -o -name 'google-chrome' -o -name 'google-chrome-stable' 2\u003e/dev/null | head -5 || echo 'none found') \u0026\u0026 echo '' \u0026\u0026 echo '=== Check /usr/bin for browsers ===' \u0026\u0026 ls /usr/bin/*chrom* /usr/bin/*firefox* /usr/local/bin/*chrom* 2\u003e/dev/null || echo 'no browser binaries in standard paths'","timeout":15},"next_movements":[{"content":"检查node/npm是否可用，若可用则使用puppeteer(自带Chromium下载)执行浏览器验证","id":"check_node_puppeteer","op":"doing"}]}
```

