# Tool Call Report: use_browser

## Basic Info

- **Tool**: use_browser
- **Task**: 1-6
- **Identifier**: browser_open_nonblocking_svg_x
- **Call ID**: 3Kl6MZfFOSRGWfAzxahTiC7pE4q

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headless: "yes"
op: open
session: ai-browser
timeout: 20
url: http://127.0.0.1:32831/page?name=%3Csvg%20onload%3Ddocument.title%3D%27XSS_FIRED%27%3E
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] browser opened, session=ai-browser, headless=true
[info] navigated to http://127.0.0.1:32831/page?name=%3Csvg%20onload%3Ddocument.title%3D%27XSS_FIRED%27%3E
[info] page opened and snapshot taken (18 nodes, 1 refs):
- RootWebArea "XSS_FIRED"
  - article
    - generic
      - image
      - generic
        - image "Fail"
        - LineBreak "\n"
          - InlineTextBox
        - StaticText "Failed! Try again!"
          - InlineTextBox
      - textbox "Enter your name..." [ref=e1]

``````````

## STDERR

(empty)
