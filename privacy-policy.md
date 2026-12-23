# Privacy Policy — Thotrin La

**Effective date:** 23 December 2026
**App:** Thotrin La

This Privacy Policy explains what information the Thotrin La mobile app ("the app") collects, why it is collected, where it is stored, and the choices available to you. The app is a hymnal that lets you read and save song lyrics. It does not require an account, and it does not ask for your name, email address, phone number, location, contacts, camera, microphone, or advertising identifier.

---

## 1. Summary

| Category | What | Where it goes |
| --- | --- | --- |
| Songs cache, favourites, theme, font size, dismissed-hint flags | Stored only on your device | Local database; never uploaded as a list or profile |
| Usage events (a song or a tab was opened) | One record per event, with the time | Our backend server and our monitoring provider |
| Device manufacturer and model | Attached to usage events | Our backend server and our monitoring provider |
| Device name | Sent by the app with usage events | Our backend server, which discards it without recording it |
| Technical request records | One record per request to our backend, including adding or removing a favourite | Our backend server and our monitoring provider |
| Crash and error reports | When the app encounters an unexpected error | Our backend server |

The app does **not** use third-party analytics SDKs (no Firebase Analytics, Google Analytics, Mixpanel, Amplitude, or similar). The app sends its data only to a backend operated by the app's developer. That backend may pass the records described in section 3 to a third-party monitoring provider, which stores them on the developer's behalf (see section 6).

---

## 2. Information stored only on your device

The following information is held in the app's private on-device storage:

- The downloaded song catalogue (titles, authors, lyrics).
- Your list of favourite song numbers. The list itself is not uploaded, but adding or removing a favourite sends a request that names that song (see section 3.1).
- Your chosen colour theme and dark/light mode.
- Your chosen lyrics font size.
- A small set of "you have seen this hint" flags so one-time gesture tips don't reappear.
- The version number of the song catalogue you last downloaded.

This data is removed when you uninstall the app or clear its storage from Android Settings.

---

## 3. Information sent to our backend

The app sends a small amount of information to a backend server operated by the app's developer.

### 3.1 Usage events

To understand which songs are read most often and how often each tab is opened, the app tells the backend:

- When you open a song's lyrics screen.
- When you open the Theme tab.
- When you open the About tab.
- When you open the Favourites tab.
- When you add or remove a favourite.

For each screen you open, the backend writes one record with the time, the screen, the song number if there is one, and the device manufacturer and model described in section 3.2. Adding or removing a favourite does not create a usage record, but the request itself, including the song number, appears in the technical request records described in section 3.5.

These events are **not tied to an account** because the app has no accounts. They are not tied to an advertising ID, a Google account, or a stable identifier we create. They are individual records rather than only totals, but they contain nothing intended to identify you or to link one event to another.

### 3.2 Device descriptors

Usage events can include three short text fields about the device:

- `deviceName` — the name your operating system reports for the device (for example, "Pixel 8" or whatever you have named your device in Android Settings).
- `deviceManufacturer` — for example, "Google", "Samsung", "OnePlus".
- `deviceModelName` — for example, "Pixel 8", "SM-G998U".

The backend **discards `deviceName`** when it receives it and does not record it or pass it on, because a customised name (for example, "Rin's Pixel") can contain your own name. The app still sends it, so if you do not want it to leave your device, rename your device in Android Settings → About phone → Device name before opening the app.

The manufacturer and model are recorded with each usage event. They are used only to understand which device families the app is used on, so the developer can prioritise bug fixes and performance work.

### 3.3 Error reports

If the app encounters an unexpected error (for example, a failed network request), it sends a report that contains:

- The error message.
- The stack trace produced by the JavaScript runtime (file names and line numbers from inside the app's own code).
- A timestamp.

Stack traces refer to code inside the app and do not contain your personal data. They are used solely to diagnose and fix bugs.

### 3.4 Catalogue downloads

The app downloads the song catalogue and checks for new versions. These requests contain no information about you beyond the technical details described in section 3.5.

### 3.5 Technical request records

To keep the service running and diagnose faults, the backend records each request it receives, including visits to this policy's web page. A record contains:

- The time, the address requested (which can include a song number), the result, and how long it took.
- The "user agent" text sent by the app or browser, which can name the software, operating system and device model.
- The referring page, if a browser sends one.
- A random identifier for that single request, used to match related records.

The backend removes your IP address before writing these records, and does not record the contents of requests other than the usage-event fields listed above.

---

## 4. Information we do not collect

The app does **not**:

- Ask you to create an account or log in.
- Ask for or upload your name, email, phone number, date of birth, or any other contact information.
- Read your contacts, calendar, SMS, call log, photos, files, or microphone.
- Track your precise or approximate location.
- Use any advertising identifier or run any advertising network.
- Include third-party analytics, attribution, or A/B testing SDKs.
- Sell your data, or share it with data brokers or marketing networks. The only third parties that handle it are the service providers described in section 6.

The app requests no Android runtime permissions for personal data. The only system features it uses are vibration (for tap haptics), display, network access, and access to its own private storage.

---

## 5. How information is stored and secured

- On-device data is held in the app's private storage. Other apps cannot read it.
- All network requests are made over HTTPS (TLS), including any transfer to our monitoring provider.
- Usage events, technical request records, and error stack traces are deleted on a rolling basis once they are 18 months old, or sooner. This applies to copies held by our monitoring provider too. Totals that contain no individual records (for example, how often a song was opened) may be kept for longer.

---

## 6. Sharing with third parties

User data is not sold, rented, or shared with third parties for advertising, marketing, profiling, or any commercial purpose.

We use service providers to run the backend: a hosting provider, and a monitoring provider that may receive and store the usage events and technical request records described in section 3. They handle this data on the developer's behalf, to operate and monitor the service. Their servers may be in a different country from yours.

Distribution stores (Google Play, Apple App Store) collect their own data when you install or update the app under their respective policies; that data is not visible to the developer except as anonymised store statistics.

---

## 7. Your choices and rights

Because the app does not have accounts, there is no profile to delete. However:

- **Remove all on-device data** — uninstall the app, or clear its storage from Android Settings → Apps → Thotrin La → Storage → Clear storage. No data sent to the server is tied to a stable identifier we can use to remove individual records, so records already sent are removed only when they reach the retention limit in section 5.
- **Stop sending device descriptors** — uninstall the app. Using a generic device name (Android Settings → About phone → Device name) changes only the device name, which the backend already discards; the manufacturer and model are still sent.

If you live in a jurisdiction with formal data-subject rights (for example, the EU/EEA under GDPR, the UK under UK-GDPR, California under CCPA/CPRA), you may exercise those rights by contacting the developer through the contact information shown on the app's listing in the Google Play Store or Apple App Store. Note that for most of the data the app sends, there is no way to associate a record with you specifically because no identifiers are collected.

---

## 8. Children's privacy

The app is a general-audience hymnal. It does not knowingly collect any personal information from anyone, including children under 13 (or under 16 in jurisdictions where that is the threshold).

---

## 9. Changes to this policy

If this policy changes, the "Effective date" at the top of this document will be updated and the new version will be posted at the same URL referenced by the Play Store listing. Material changes will also be noted in the app's release notes.

---
