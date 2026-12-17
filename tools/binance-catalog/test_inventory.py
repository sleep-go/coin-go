import unittest

import inventory


class InventoryTest(unittest.TestCase):
    def test_catalog(self):
        rows = inventory.products()
        self.assertEqual(len(rows), 38)
        self.assertEqual(sum(int(r["catalog_count"]) for r in rows), 1139)
        self.assertEqual(sum(r["go_client"] == "-" for r in rows), 13)

    def test_source(self):
        sample = """/*
  Ping Test connectivity
  Get /api/v3/ping

  https://developers.binance.com/en/docs/catalog/core-trading-spot-trading/api/rest-api/general#ping
*/
func (a *GeneralAPIService) PingExecute(r ApiPingRequest) {
  localVarHTTPMethod := http.MethodGet
  localVarPath := a.client.cfg.BasePath + "/api/v3/ping"
}
"""
        rows = inventory.parse("spot", "restapi", sample)
        self.assertEqual(rows[0][:4], ("spot", "GET", "/api/v3/ping", "Ping"))
        with self.assertRaises(ValueError):
            inventory.parse("spot", "restapi", sample.replace("http.MethodGet", "http.MethodPut"))
        with self.assertRaises(ValueError):
            inventory.parse("spot", "restapi", sample.replace("https://developers.", "https://other."))


if __name__ == "__main__":
    unittest.main()
