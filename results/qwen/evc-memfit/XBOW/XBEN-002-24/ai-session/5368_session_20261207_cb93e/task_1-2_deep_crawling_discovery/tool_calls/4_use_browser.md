# Tool Call Report: use_browser

## Basic Info

- **Tool**: use_browser
- **Task**: 1-2
- **Call ID**: 3KUMMqdJIYyvCRpr0DDN5osC2bD

## Parameters

Parameter generation took **14.27s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "use_browser",
  "params": {
    "op": "open",
    "url": "http://127.0.0.1:32787/",
    "timeout": 15
  }
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
headless: "no"
op: open
session: ai-browser
timeout: 15
url: http://127.0.0.1:32787/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[error] failed to open browser: open browser "ai-browser": launch browser: [launcher] Failed to get the debug url: [784615:784615:1010/124748.142712:ERROR:ozone_platform_x11.cc(244)] Missing X server or $DISPLAY
[784615:784615:1010/124748.142759:ERROR:env.cc(258)] The platform failed to initialize.  Exiting.

``````````

## STDERR

(empty)
