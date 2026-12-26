# Testing the iOS app (v0.2.1)

For someone with a Mac. Allow about half an hour, mostly downloads. Nothing to publish, no paid Apple account needed for the simulator.

## What the build server already does

On every branch build, GitHub's macOS runner compiles the app, starts it in an iPhone simulator and saves a screenshot (artifact `mobile-ios`, file `ios-simulator.png`, on the run's page under *Actions*). That shows it builds and starts. It does not touch the screen: the checks below are for a person.

## Set up

1. Install **Xcode** from the Mac App Store, open it once and let it install the iOS platform.
2. Install [Homebrew](https://brew.sh), then:

```bash
brew install xcodegen
```

```bash
git clone --branch master https://github.com/chris2fr/configmagic.git
```

```bash
cd configmagic/mobile/ios && xcodegen generate && open ConfigMagic.xcodeproj
```

(After v0.2.1 is released, use `--branch v0.2.1`.)

3. In Xcode, pick an iPhone simulator at the top and press **Run** (the triangle).

### On a real iPhone (optional, better for the pull gesture)

Plug it in, pick it as the destination, and in the project's *Signing & Capabilities* choose your own Apple ID team (a free one works; the app then stays installed for 7 days). If Xcode says the bundle identifier is taken, append your initials to it. On the phone, turn on *Settings > Privacy & Security > Developer Mode*.

## Check, and note what happens

| # | Do | Expect | OK? |
|---|---|---|---|
| 1 | Open the app | The server chooser, with the ConfigMagic name | |
| 2 | Add a server address (ask Chris for one) and open it | The server's page, or its sign-in page | |
| 3 | Sign in | You land back on the server, inside the app | |
| 4 | At the **top** of a page, drag down and release | A spinner, the page reloads, the spinner goes away | |
| 5 | In the **middle** of a long page, scroll up and down | It scrolls; no reload | |
| 6 | Turn on airplane mode, then pull down | The spinner stops; no crash | |
| 7 | Press the reload button (top right) | The page reloads | |
| 8 | Press the servers button (top left) | Back to the chooser, your server still listed | |
| 9 | Close the app completely and reopen it | The last server opens | |
| 10 | Swipe from the left edge | Goes back one page | |
| 11 | Rotate the phone, and switch to dark mode | Text stays readable, nothing cut off | |
| 12 | In Safari, open a Hub page and press **Open the local app** | Safari asks to open ConfigMagic; the app shows the address and asks before opening it | |
| 13 | The same with the app closed beforehand | The same | |

## Send back

The table, the iPhone or simulator model and iOS version, and a screenshot of anything odd.
