"""The services run on temporary folders: who may see what, and the row of site links."""
import importlib.util, os, pathlib, sys, tempfile, threading, unittest, urllib.error, urllib.request

HERE = pathlib.Path(__file__).resolve().parent


def load(name):
    spec = importlib.util.spec_from_file_location(name.replace("-", "_"), HERE / (name + ".py"))
    mod = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(mod)
    return mod


class Services(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        sys.dont_write_bytecode = True
        cls.tmp = tempfile.TemporaryDirectory()
        os.environ.update(ACCES_DEPOTS=cls.tmp.name, ACCES_DATA=cls.tmp.name)
        cls.acces = load("acces-demandes")
        cls.server = cls.acces.ThreadingHTTPServer(("127.0.0.1", 0), cls.acces.H)
        threading.Thread(target=cls.server.serve_forever, daemon=True).start()

    @classmethod
    def tearDownClass(cls):
        cls.server.shutdown()
        cls.server.server_close()
        cls.tmp.cleanup()

    def get(self, path, headers):
        req = urllib.request.Request("http://127.0.0.1:%d%s" % (self.server.server_address[1], path), headers=headers)
        opener = urllib.request.build_opener(urllib.request.ProxyHandler({}))
        with opener.open(req, timeout=10) as r:
            return r.read().decode()

    def test_needs_the_gate_header(self):
        with self.assertRaises(urllib.error.HTTPError) as e:
            self.get("/", {})
        self.assertEqual(e.exception.code, 401)
        e.exception.close()

    def test_row_of_links(self):
        page = self.get("/", {"X-Forwarded-Email": "a@example.org", "Accept-Language": "en"})
        order = [page.index(">%s<" % n) for n in ("www", "Public", "Fossil", "App", "Access", "Admin", "Console", "resdigita.org")]
        self.assertEqual(order, sorted(order))
        self.assertIn("<b>Access</b>", page)
        self.assertIn("<b>Accès</b>", self.get("/", {"X-Forwarded-Email": "a@example.org"}))

    def test_administrator_sees_the_project_requests(self):
        saved = self.acces.NOUVEAUX, self.acces.est_admin
        self.acces.NOUVEAUX, self.acces.est_admin = self.tmp.name, lambda c: c == "admin@example.org"
        try:
            self.assertIn('href="/projets"', self.get("/", {"X-Forwarded-Email": "admin@example.org"}))
            self.assertNotIn('href="/projets"', self.get("/", {"X-Forwarded-Email": "a@example.org"}))
        finally:
            self.acces.NOUVEAUX, self.acces.est_admin = saved


if __name__ == "__main__":
    unittest.main()
