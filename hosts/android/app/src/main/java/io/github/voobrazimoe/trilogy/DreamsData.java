package io.github.voobrazimoe.trilogy;

import android.content.ContentResolver;
import android.database.Cursor;
import android.net.Uri;
import android.provider.OpenableColumns;
import java.io.File;
import java.io.IOException;
import java.io.InputStream;
import java.nio.file.Files;

/**
 * Copies what the player picked to private storage, where the engine's own
 * importer (the one of the desktop versions) finds and checks the game.
 */
final class DreamsData implements GameData {
    private final HostActivity host;
    private final File root, picked, state;
    DreamsData(HostActivity host) {
        this.host=host;
        root=new File(host.getNoBackupFilesDir(),"Game");
        picked=new File(host.getNoBackupFilesDir(),"Picked");
        state=new File(host.getFilesDir(),"State");
    }
    public boolean start() throws IOException {
        // What an import the system ended halfway left behind.
        PickedGame.remove(picked);
        File[] children=root.listFiles();
        if (children!=null) for (File child:children) if (child.getName().startsWith(".")) PickedGame.remove(child);
        File data=HostActivity.importGame(null,root);
        if (data!=null) run(data);
        return data!=null;
    }
    private void run(File data) throws IOException {
        Files.createDirectories(state.toPath());
        host.engineCall(1,data,state);
    }
    public void folder(Uri tree) throws IOException {
        Documents documents=new Documents(host.getContentResolver(),tree);
        run(new PickedGame(new PickedGame.Source() {
            public void list(String id,PickedGame.Visitor visitor) throws IOException {
                for (Documents.Entry entry:documents.list(id)) visitor.entry(entry.id,entry.name,entry.folder);
            }
            public InputStream open(String id) throws IOException { return documents.open(id); }
        },picked,this::importCopy).folder(documents.root()));
    }
    private File importCopy(File copy) throws IOException {
        File data=HostActivity.importGame(copy,root);
        if (data==null) throw new IOException("Nothing was imported");
        return data;
    }
    public boolean secondPicksFile() { return true; }
    public void file(Uri document) throws IOException {
        ContentResolver resolver=host.getContentResolver();
        String name=null;
        try (Cursor cursor=resolver.query(document,new String[]{OpenableColumns.DISPLAY_NAME},null,null,null)) {
            if (cursor!=null && cursor.moveToFirst()) name=cursor.getString(0);
        }
        try (InputStream input=resolver.openInputStream(document)) {
            run(PickedGame.file(input,name,picked,this::importCopy));
        }
    }
    public String failure(String detail) {
        if (PickedGame.diskFull(detail))
            return "Not enough free space on this device to import the game.";
        return "No Pinball Dreams found there. Select the GOG installer, or the folder with PD.EXE or PD2.EXE.";
    }
}
