from contextlib import redirect_stdout
import hashlib
import io
import json
from pathlib import Path
import tempfile
import unittest
from unittest.mock import call, patch

import apply_source_pack


class ApplySourcePackTests(unittest.TestCase):
    def setUp(self):
        temp = tempfile.TemporaryDirectory()
        self.addCleanup(temp.cleanup)
        self.root = Path(temp.name)
        self.config = {"kind": "html", "name": "测试书源", "book": {"title": {"selector": "h1"}}}
        self.sample = {"url": "https://example.com/book", "title": "测试书", "author": "作者"}
        self.qidian = {"id": "qidian", "config": {"name": "起点"}, "enabled": True, "version": 1}

    def apply_pack(self):
        pack = self.root / "pack.json"
        raw = json.dumps({"format": "personal-library/source-pack@1", "sources": [{
            "config": self.config, "sample": self.sample, "provenance": {"repository": "example"},
        }]}).encode()
        pack.write_bytes(raw)
        with redirect_stdout(io.StringIO()):
            apply_source_pack.apply(pack, hashlib.sha256(raw).hexdigest(),
                                    "http://127.0.0.1:6870", "https://example.com", self.root)

    @patch.object(apply_source_pack, "Client")
    def test_conflicting_existing_source_is_left_enabled(self, client_type):
        client = client_type.return_value
        existing = {"id": "existing", "config": {**self.config, "book": {"title": {"selector": "h2"}}},
                    "enabled": True, "version": 3}
        client.request.return_value = {"sources": [self.qidian, existing]}

        with self.assertRaisesRegex(RuntimeError, "different rules"):
            self.apply_pack()

        client.set_enabled.assert_not_called()
        client.request.assert_called_once_with("/api/v1/manage/sources")

    @patch.object(apply_source_pack, "Client")
    def test_incomplete_search_case_is_rejected_before_source_changes(self, client_type):
        client = client_type.return_value
        existing = {"id": "existing", "config": self.config, "enabled": True, "version": 3}
        client.request.return_value = {"sources": [self.qidian, existing]}
        self.sample.update(query="测试书", searchChecks=[{"query": "缺少书名"}])

        with self.assertRaisesRegex(ValueError, "incomplete"):
            self.apply_pack()

        client.set_enabled.assert_not_called()
        client.request.assert_called_once_with("/api/v1/manage/sources")

    @patch.object(apply_source_pack, "checked_source")
    @patch.object(apply_source_pack, "Client")
    def test_later_failure_disables_the_source_enabled_by_this_run(self, client_type, check):
        client = client_type.return_value
        before = {"id": "existing", "config": self.config, "enabled": False, "version": 3}
        enabled = {**before, "enabled": True, "version": 4}
        client.request.side_effect = [{"sources": [self.qidian, item]} for item in (before, enabled)]
        client.set_enabled.side_effect = [enabled, {**enabled, "enabled": False, "version": 5}]
        check.side_effect = [(True, {}), (False, {})]

        with self.assertRaisesRegex(RuntimeError, "failed after enabling"):
            self.apply_pack()

        self.assertEqual(client.set_enabled.call_args_list, [call(before, True), call(enabled, False)])
