# Counter PC setup

This turns a Windows 10 or 11 PC into a register. Do it once per PC. It takes about 20 minutes, plus a manager's sign-in at the end.

You need:
- the POS address, for example `https://pos.yourcompany.com`;
- a branch manager (or owner) account for this branch;
- the register already added under Settings → Registers in the back office;
- the receipt printer (58 or 80 mm) connected and its Windows driver installed.

## 1. Protect the PC

Sales made while the internet is down are kept only on this PC until they sync. Before anything else:

- Give the Windows account a sign-in password.
- Turn on BitLocker (Settings → Privacy & security → Device encryption, or BitLocker on Windows Pro).
- Set Windows Update active hours to cover store hours, so the PC doesn't restart while trading.

## 2. Create a separate Edge profile named "POS"

Use the POS only in its own Edge profile. People can browse and clear their own browsing data in other profiles without touching the register's data.

1. Open Microsoft Edge, click the profile picture at the top left, then **Other profiles** → **Set up new personal profile** → **Start without your data**.
2. Name the profile **POS**.
3. In the POS profile, open `edge://settings/system` and switch off:
   - **Startup boost**
   - **Continue running background extensions and apps when Microsoft Edge is closed**

   With these off, Edge really closes when the POS window closes, so the printing setting in step 5 takes effect each time the POS starts.
4. Never use **Clear browsing data**, **Reset settings** or **Remove profile** on the POS profile. That deletes sales that haven't synced.

## 3. Set the receipt printer as the Windows default

Settings → Bluetooth & devices → Printers & scanners:
1. Turn off **Let Windows manage my default printer**.
2. Select the receipt printer → **Set as default**.
3. Open **Printing preferences** and choose the paper width (58 or 80 mm). If the driver has a margins option, set no margins.

## 4. Install the POS as an app

1. In the POS profile, go to `https://pos.yourcompany.com/pos`.
2. Click the app icon in the address bar (**App available. Install POS register**), or use the menu: **Apps** → **Install this site as an app**.
3. Allow it to create a desktop shortcut and to pin it to the taskbar.

The POS now opens in its own window. Use that window from now on, not a browser tab.

## 5. Turn on silent receipt printing

Without this, every receipt opens a print dialog.

1. Right-click the POS desktop shortcut → **Properties**.
2. In **Target**, add a space and `--kiosk-printing` at the very end, after the existing `--app-id=...` part. Example:

   ```
   "C:\Program Files (x86)\Microsoft\Edge\Application\msedge_proxy.exe" --profile-directory="Profile 1" --app-id=abcdefghijkl --kiosk-printing
   ```
3. Click OK. Unpin the old taskbar icon and pin this shortcut instead, so staff always start the POS through it.

If receipts still show a dialog, close every Edge window (check that no Edge process remains in Task Manager), then start the POS from this shortcut again.

## 6. Run the register check

In the POS window, go to `/pos/check` (or click **Run register check** if the POS shows a storage warning). It checks:
- that the browser granted persistent storage, so the register's data isn't evicted when the disk fills;
- that the local database works and is fast enough;
- that the pricing engine loads;
- that a sample receipt prints.

Everything should pass. If persistent storage isn't granted, make sure you opened the installed app from the POS profile, not a normal tab.

## 7. Register the PC

1. Open the POS from the shortcut. It shows **Set up this PC as a register**. This needs an internet connection.
2. A branch manager signs in with their back-office username and password.
3. Choose the branch and the register. A register can be set up on one PC at a time.
4. The POS downloads products, prices, users and settings. Then the cashier sign-in screen appears.

In the back office, Sales → Register status now shows the PC with its first sync.

## 8. Test before the first shift

1. A cashier signs in with their PIN, opens a shift with the float, sells one item, and prints the receipt.
2. Unplug the network cable (or turn off Wi-Fi). Sell another item. The POS shows the offline warning; click **I understand**. The red banner shows one unsynced sale.
3. Plug the network back in. The banner turns green, **All sales synced**, and disappears.
4. Void the test sales from Menu → Sales and returns, then close the shift.

## Replacing or losing a PC

- **Planned replacement:** close the shift on the old PC and wait until the sync chip shows no unsynced records. Then in the back office, Sales → Register status → **Revoke** the old device, and set up the new PC as above with the same register.
- **PC broken or stolen:** revoke it at once under Register status. If the old PC still starts and shows unsynced records, a manager can use Menu → **Export unsynced** on it, then upload the file under Register status → **Import emergency export**.
