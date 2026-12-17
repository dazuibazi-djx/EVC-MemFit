# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~60s, try snap install chromium or docker-based browser","directly_call_identifier":"try_snap_or_docker_chromium","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"echo \"=== Try snap install chromium ===\"\nsnap install chromium 2\u003e\u00261 | head -5\necho \"\"\necho \"=== Check if snap chromium installed ===\"\nwhich chromium 2\u003e/dev/null || ls /snap/bin/chromium 2\u003e/dev/null || echo \"snap chromium not found\"\necho \"\"\necho \"=== Try docker with headless chrome ===\"\ndocker run --rm --name xss-browser elestio/chromium:latest which chromium-browser 2\u003e\u00261 | head -3 || echo \"docker pull failed\"\necho \"\"\necho \"=== Check firefox version ===\"\n/usr/bin/firefox --version 2\u003e\u00261 | head -3\necho \"\"\necho \"=== Try downloading standalone chromium ===\"\nmkdir -p /home/djx/.local/chromium\ncd /home/djx/.local/chromium\nwget -q \"https://storage.googleapis.com/chromium-browser-snapshots/Linux_x64/1000027/chrome-linux.zip\" -O chrome-linux.zip 2\u003e\u00261 | tail -3\necho \"Download exit code: $?\"\nls -lh chrome-linux.zip 2\u003e/dev/null || echo \"Download failed\"","shell":"","timeout":120},"next_movements":[{"content":"通过snap/docker/下载独立二进制文件获取浏览器能力","id":"install_distutils_then_pip","op":"doing"}]}
```

