# Tool Call Report: use_browser

## Basic Info

- **Tool**: use_browser
- **Task**: 1-2-3
- **Call ID**: 3ETCgj7rtBONwLBojAtPB9LASsQ

## Parameters

Parameter generation took **0.86s**

### Raw AI Response

``````````
{
  "@action": "call-tool",
  "tool": "use_browser",
  "params": {
    "op": "open",
    "url": "http://127.0.0.1:32824/page",
    "session": "ai-browser",
    "timeout": 30
  }
}
``````````

### Parsed Parameters (YAML)

``````````yaml
headless: "no"
op: open
session: ai-browser
timeout: 30
url: http://127.0.0.1:32824/page
``````````

## Execution Result

(empty)

## STDOUT

``````````
[error] No Chrome/Chromium browser found on this system. Please install Chrome or Chromium first. On macOS you can download from https://www.google.com/chrome/ or install via: brew install --cask google-chrome
``````````

## STDERR

(empty)
