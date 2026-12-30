import unittest, unittest.mock as mock, tempfile, pathlib, engine, voice
class Tests(unittest.TestCase):
    def test_artifacts(self):
        self.assertEqual(len(engine.SYMBOLS),84)
        self.assertEqual(len(engine.IDS),84)
        self.assertEqual(engine.MAP["Z"],"ʒ")
    def test_split(self):
        self.assertEqual(engine.chunks("سلام! خوبم."),["سلام!","خوبم."])
        self.assertTrue(all(len(x)<=120 for x in engine.chunks("سلام "*200)))
    def test_validation(self):
        for req in [{"text":""},{"text":"hello","model":"x"},{"text":"سلام","model":"studio"},{"text":"سلام","speed":2}]:
            with self.assertRaises(ValueError):voice.generate(req)
    def test_save(self):
        with tempfile.TemporaryDirectory() as d, mock.patch.object(voice,"generate",return_value=b"wave"):
            p=pathlib.Path(d)/"out.wav"
            self.assertEqual(voice.save({},p)["bytes"],4)
            with self.assertRaises(FileExistsError):voice.save({},p)
    def test_catalog(self):
        self.assertEqual(voice.catalog()["fast"]["voices"],["mana","parisa","maya"])
if __name__=="__main__":unittest.main()
