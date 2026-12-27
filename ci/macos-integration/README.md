# macOS release integration

Run **macOS release integration** manually from `main`. The two hosted
macOS jobs (15 by default, 26 optional) install the original v2.6.2 Universal ZIP under the runner's
~/Applications, check the pinned SHA-256, version, architectures and executable,
then launch the installed binary with --connect. No rebuilding, signing, or
Gatekeeper configuration changes. Signature and OS policy assessments are
observations, not a claim about first launch after a browser download.

- Each job creates ephemeral AsyncSSH servers on loopback with different
  host keys. The servers only allow SSH direct-tcpip to one local HTTP test
  target. They reject external forwarding, including the app's exit IP probes.
- The release uses Apple's OpenSSH client. Test a mismatched host key, four
  simultaneous key logins, parallel SOCKS5 requests and switching endpoints
  by restarting with a different saved configuration. Firefox uses the PAC
  checked against both binary slices with only the test port substituted.
  The four screenshots capture the HTTP route actually observed by Firefox.
- A separate system OpenSSH client performs mandatory password authentication
  and SOCKS5 transfer. The app's native password dialog is a separate check
  gated on Accessibility permissions. A skip leaves that UI unverified.
- A temporary HOME isolates app settings. OpenSSH can also read the account
  home. Restore known_hosts after use. Terminate test process groups and
  remove the temporary app, keys and test credentials. Hosted VMs only.
- Download the per-architecture artifacts for the bilingual HTML report,
  JSON, check log and Firefox screenshots. Retention is 14 days. Treat logs and artifacts as public. Use only synthetic data. No release write access.
