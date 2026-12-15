"""Small import graphs for the frontend boundary check."""

import unittest

from deps import audit, EDITOR, ENGINE, UI


MODULE = "example.org/app"
CONTROLS = MODULE + "/" + UI
PROJECT = MODULE + "/" + EDITOR + "/project"
HELPER = MODULE + "/internal/frontend/helper"
EBITEN = ENGINE + "/v2"


class DependencyTests(unittest.TestCase):
    def test_shared_control_cannot_reach_project_through_helper(self):
        test = f"{CONTROLS}_test [{CONTROLS}.test]"
        graph = {CONTROLS: [EBITEN], test: [HELPER], HELPER: [PROJECT]}
        failures, _ = audit(graph, {CONTROLS: CONTROLS, test: CONTROLS}, MODULE)
        self.assertEqual(failures, {
            "shared UI depends on application code: internal/frontend/ui_test "
            "[internal/frontend/ui.test] -> internal/frontend/helper -> internal/smsengine/gui/editor/project"
        })

    def test_shared_control_cannot_import_asset_rules(self):
        for target in ("internal/romkit/tile", "romkit/sms", EDITOR + "/tiles"):
            with self.subTest(target=target):
                graph = {CONTROLS: [MODULE + "/" + target]}
                failures, _ = audit(graph, {CONTROLS: CONTROLS}, MODULE)
                self.assertEqual(failures, {f"shared UI depends on application code: {UI} -> {target}"})

    def test_project_test_cannot_reach_renderer(self):
        test = f"{PROJECT} [{PROJECT}.test]"
        graph = {test: [CONTROLS], CONTROLS: [EBITEN]}
        failures, _ = audit(graph, {test: PROJECT}, MODULE)
        self.assertEqual(failures, {f"{EDITOR}/project [{EDITOR}/project.test] -> {UI} -> {EBITEN}"})

    def test_editor_can_consume_both_controls_and_project(self):
        editor = MODULE + "/" + EDITOR
        graph = {editor: [CONTROLS, PROJECT], CONTROLS: [EBITEN, MODULE + "/internal/frontend/interaction"]}
        failures, groups = audit(graph, {p: p for p in graph}, MODULE)
        self.assertFalse(failures)
        self.assertEqual(groups["direct"], {UI})
        self.assertEqual(groups["indirect"], {EDITOR})
