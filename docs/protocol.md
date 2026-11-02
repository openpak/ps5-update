# Protocol: ps5-update

Purpose: keep consoles on their current (exploitable) firmware. The update check is answered with a list that names
only the version the console already has, and no download is ever offered.

## Served

| Request | Answer |
|---|---|
| `GET /update/ps4/list/<region>/ps4-updatelist.xml` (region `[a-z]{2,3}`) | `200 text/xml`, list below |
| `GET /update/ps5/<anything>` | `200 text/xml`, same list (region `us`); a path ending `.PUP` is `404` |
| `GET /healthz` | `200 {"status":"ok"}` |
| anything else | `404` |

The version is taken from the query (`version`, `sysver`, `sys_ver`, `fw`, `v`, first that looks like `NN.NN`),
otherwise `PS5_UPDATE_VERSION` (default `13.60`). Responses are `Cache-Control: no-cache, no-store`.

```xml
<?xml version="1.0" ?>
<update_data_list>
	<region id="us">
		<force_update>
			<system_pup label="13.60"/>
		</force_update>
		<system_pup label="13.60"/>
	</region>
</update_data_list>
```

Every request is logged as `update-request` with kind, method, host, path, query and user agent so the real PS5
paths can be learned from a console.

## Sources and what is verified

- Known (PRD and internal protocol notes): hosts `pc.ps5.update.playstation.net` and `fus01`/`dus01`/`hus01
  .ps5.update.playstation.net`; the PUP lives under
  `/update/ps5/official/<key>/image/<date>/sys_<hash>/PS5UPDATE.PUP`.
- PS4 list path `/update/ps4/list/<region>/ps4-updatelist.xml` and the `region`/`force_update`/`system_pup label`
  element names come from the task brief; I could not retrieve a PS4 sample (psdevwiki returned 403).
- The nearest documented relative is the PS Vita list
  `/update/psp2/list/<region>/psp2-updatelist.xml` (`update_data_list` > `region` > `version` > `update_data`/`image`):
  https://playstationdev.wiki/psvitadevwiki/Psp2-updatelist.xml and
  https://gist.github.com/parkerlreed/fb27322aec383cd80937c9120de7312e. The shape here follows the PS4 description,
  not the Vita one.
- A web search for a PS5 `updatelist.xml` found nothing. PS5 title-update XML (a different service,
  `sgst.prod.dl.playstation.net`) is not predictable, per https://pypi.org/project/ps5-updates/.

## Unverified

- Whether the PS5 firmware asks any list file at all, its path, and its format. The catch-all returns the PS4-style
  list on the guess that it is similar.
- Whether the console reports its version (query keys above are guesses) and whether it requires HTTPS.
- Whether `force_update` with the current label means "nothing to do" to the firmware; a list with no image may be
  treated as an error by the console. Check the logs from a real console and adjust.
