package io.github.voobrazimoe.trilogy;

import java.io.*;
import java.nio.file.*;
import java.util.*;

public final class PickedGameTest {
    static void check(boolean value) { if (!value) throw new AssertionError(); }
    static final class Folder implements PickedGame.Source {
        int opened;
        public void list(String id,PickedGame.Visitor visitor) {
            File[] files=new File(id).listFiles();
            Arrays.sort(files);
            for (File file:files) visitor.entry(file.getPath(),file.getName(),file.isDirectory());
        }
        public InputStream open(String id) throws IOException { opened++; return new FileInputStream(id); }
    }
    static Path root;
    static void put(String name) throws IOException {
        Path path=root.resolve("pick").resolve(name);
        Files.createDirectories(path.getParent()); Files.write(path,name.getBytes());
    }
    static void fresh() throws IOException { PickedGame.remove(root.toFile()); Files.createDirectories(root.resolve("pick")); }
    static List<String> tree(File copy) throws IOException {
        try (var walk=Files.walk(copy.toPath())) {
            List<String> names=new ArrayList<>();
            walk.filter(Files::isRegularFile).forEach(p->names.add(copy.toPath().relativize(p).toString()));
            Collections.sort(names); return names;
        }
    }
    /** What each attempt handed to the importer; accepts the one holding wanted. */
    static List<List<String>> attempts;
    static File run(Folder source,String wanted) throws IOException {
        attempts=new ArrayList<>();
        File scratch=root.resolve("scratch").toFile(), game=root.resolve("game").toFile();
        try {
            return new PickedGame(source,scratch,copy->{
                List<String> names=copy.isDirectory() ? tree(copy) : List.of(copy.getName());
                attempts.add(names);
                if (!names.contains(wanted)) throw new IOException("not "+wanted);
                return game;
            }).folder(root.resolve("pick").toString());
        } finally { check(!scratch.exists()); }
    }
    public static void main(String[] args) throws IOException {
        root=Files.createTempDirectory("picked");
        try {
            fresh(); put("PD.EXE"); put("TABLE2M.IGN"); put("saves/old.bin");
            check(run(new Folder(),"PD.EXE")!=null);
            check(attempts.equals(List.of(List.of("PD.EXE","TABLE2M.IGN"))));

            // An installed copy one level down; the rest of the pick is not read.
            fresh(); put("movie.mkv"); put("photos/a.jpg"); put("Pinball Dreams/game.gog"); put("Pinball Dreams/DELUXE/HISCORES.PD1");
            put("Pinball Dreams/MUSIC/Track02.ogg"); put("Pinball Dreams/DOSBOX/dosbox.exe");
            Folder source=new Folder();
            check(run(source,"game.gog")!=null && source.opened==3);
            check(attempts.equals(List.of(List.of("DELUXE/HISCORES.PD1","MUSIC/Track02.ogg","game.gog"))));

            // Three installers: the one of this game first, alone.
            fresh(); put("setup_pinball_fantasies.exe"); put("setup_pinball_dreams.exe"); put("tool.exe");
            check(run(new Folder(),"setup_pinball_dreams.exe")!=null);
            check(attempts.equals(List.of(List.of("setup_pinball_dreams.exe"))));

            fresh(); put("a.txt"); put("b/c/d/e/PD.EXE");
            try { run(new Folder(),"PD.EXE"); check(false); } catch (IOException none) { check(attempts.isEmpty()); }

            // The importer's reason reaches the player's log.
            fresh(); put("PD2.EXE");
            try { run(new Folder(),"x"); check(false); } catch (IOException reason) { check(reason.getMessage().equals("not x")); }

            File scratch=root.resolve("scratch").toFile();
            for (String name:new String[]{"setup.exe",null,"../evil.exe"}) {
                File[] seen={null};
                PickedGame.file(new ByteArrayInputStream(new byte[]{1}),name,scratch,copy->{ seen[0]=copy; check(copy.isFile()); return copy; });
                check(seen[0].getParentFile().equals(scratch) && !scratch.exists());
            }

            DreamsGame game=new DreamsGame();
            SemanticUi ui=new SemanticUi(game);
            ui.update(SemanticUi.SELECTOR,4,4);
            check(Arrays.equals(ui.actions(),new String[]{"Neptune","Safari","Revenge","Stall Turn","Settings"}));
            check(ui.code("Neptune")==59 && ui.code("Stall Turn")==62 && ui.code("Settings")==68);
            ui.update(SemanticUi.SELECTOR,0,4|128);
            check(ui.pointer() && ui.actions().length==0);
            for (int t=0;t<8;t++) {
                int c=game.sideColour(t), high=0, low=255;
                for (int shift=0;shift<24;shift+=8) { high=Math.max(high,c>>shift&255); low=Math.min(low,c>>shift&255); }
                check(high>=0x50 && high<0x68 && high-low<0x30);
            }
            System.out.println("PASS: picked folders, installers and files, and the Dreams selector");
        } finally { PickedGame.remove(root.toFile()); }
    }
}
