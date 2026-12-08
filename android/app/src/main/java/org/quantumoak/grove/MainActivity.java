package org.quantumoak.grove;

import android.app.Activity;
import android.os.Bundle;
import android.content.Intent;
import android.graphics.Color;
import android.widget.*;
import android.view.Gravity;
import java.io.*;
import org.json.JSONObject;
import mobile.Mobile;

public class MainActivity extends Activity {

    private TextView status;
    private TextView details;
    private Button select;
    private CheckBox trusted;

    private final int green = Color.rgb(9,21,16);
    private final int gold = Color.rgb(200,172,114);
    private final int white = Color.rgb(225,233,223);

    private TextView text(String value, int size) {
        TextView view = new TextView(this);
        view.setText(value);
        view.setTextSize(size);
        view.setTextColor(white);
        view.setPadding(0,12,0,12);
        return view;
    }

    @Override
    public void onCreate(Bundle state) {
        super.onCreate(state);

        ScrollView scroll = new ScrollView(this);
        scroll.setBackgroundColor(green);
        scroll.setFitsSystemWindows(true);

        LinearLayout layout = new LinearLayout(this);
        layout.setOrientation(LinearLayout.VERTICAL);
        layout.setPadding(32,48,32,32);
        scroll.addView(layout);

        TextView title = text("QuantumOak", 34);
        title.setTextColor(gold);
        title.setGravity(Gravity.CENTER);
        layout.addView(title);

        layout.addView(text("GROVE MOBILE", 14));
        layout.addView(text("Join the Grove", 26));

        layout.addView(text(
            "Import a trusted QuantumOak network bundle.",
            16
        ));

        status = text("Not configured", 22);
        layout.addView(status);

        trusted = new CheckBox(this);
        trusted.setText("I trust the source of this bundle");
        trusted.setTextColor(white);
        layout.addView(trusted);

        select = new Button(this);
        select.setText("Select GROVE Bundle");
        select.setBackgroundTintList(
            android.content.res.ColorStateList.valueOf(gold)
        );
        select.setTextColor(green);
        select.setEnabled(false);
        layout.addView(select);

        trusted.setOnCheckedChangeListener(
            (button, checked) -> select.setEnabled(checked)
        );

        details = text("", 15);
        layout.addView(details);

        layout.addView(text(
            "Engine bridge: " + Mobile.version(), 13
        ));

        layout.addView(text(
            "Experimental testnet software. Consensus is not running.",
            13
        ));

        select.setOnClickListener(v -> {
            Intent intent = new Intent(Intent.ACTION_OPEN_DOCUMENT);
            intent.setType("*/*");
            intent.addCategory(Intent.CATEGORY_OPENABLE);
            startActivityForResult(intent, 101);
        });


        TextView engineStatus = text(
            "Monetary engine: Stopped", 18
        );
        layout.addView(engineStatus);

        Button startEngine = new Button(this);
        startEngine.setText("Start Monetary Engine");
        layout.addView(startEngine);

        Button stopEngine = new Button(this);
        stopEngine.setText("Stop Monetary Engine");
        layout.addView(stopEngine);

        startEngine.setOnClickListener(v -> {
            startEngine.setEnabled(false);
            stopEngine.setEnabled(false);

            new Thread(() -> {
                try {
                    Mobile.startEngine(
                        new File(getFilesDir(), "oak")
                            .getAbsolutePath()
                    );

                    runOnUiThread(() -> {
                        engineStatus.setText(
                            "Monetary engine: Running"
                        );
                    });

                } catch (Exception error) {
                    runOnUiThread(() ->
                        engineStatus.setText(error.getMessage())
                    );
                } finally {
                    runOnUiThread(() -> {
                        startEngine.setEnabled(true);
                        stopEngine.setEnabled(true);
                    });
                }
            }).start();
        });

        stopEngine.setOnClickListener(v -> {
            startEngine.setEnabled(false);
            stopEngine.setEnabled(false);

            new Thread(() -> {
                try {
                    Mobile.stopEngine();

                    runOnUiThread(() ->
                        engineStatus.setText(
                            "Monetary engine: Stopped"
                        )
                    );

                } catch (Exception error) {
                    runOnUiThread(() ->
                        engineStatus.setText(error.getMessage())
                    );
                } finally {
                    runOnUiThread(() -> {
                        startEngine.setEnabled(true);
                        stopEngine.setEnabled(true);
                    });
                }
            }).start();
        });

        setContentView(scroll);

        File saved = new File(getFilesDir(), "grove.qoak");
        if (saved.exists()) {
            status.setText("Bundle previously imported");
        }
    }

    @Override
    protected void onActivityResult(
        int request, int result, Intent data
    ) {
        super.onActivityResult(request, result, data);

        if (request != 101 || result != RESULT_OK ||
            data == null || data.getData() == null) return;

        select.setEnabled(false);
        status.setText("Validating bundle...");

        new Thread(() -> {
            try {
                byte[] raw;

                try (
                    InputStream input =
                        getContentResolver().openInputStream(data.getData());
                    ByteArrayOutputStream output =
                        new ByteArrayOutputStream()
                ) {
                    if (input == null)
                        throw new IOException("Cannot open bundle");

                    byte[] buffer = new byte[8192];
                    int count;

                    while ((count = input.read(buffer)) != -1) {
                        if (output.size() + count > 16777216)
                            throw new IOException("Bundle too large");

                        output.write(buffer, 0, count);
                    }

                    raw = output.toByteArray();
                }

                JSONObject manifest = new JSONObject(
                    Mobile.validateBundle(raw)
                );

                android.util.AtomicFile saved =
                    new android.util.AtomicFile(
                        new File(getFilesDir(), "grove.qoak")
                    );

                FileOutputStream file = saved.startWrite();

                try {
                    file.write(raw);
                    saved.finishWrite(file);
                } catch (IOException error) {
                    saved.failWrite(file);
                    throw error;
                }

                File nodeHome = new File(
                    getFilesDir(), "oak"
                );

                String nodeID = Mobile.enrollNode(
                    nodeHome.getAbsolutePath(),
                    new File(getFilesDir(), "grove.qoak").getAbsolutePath()
                );

                runOnUiThread(() -> {
                    status.setText("Node enrolled");

                    details.setText(
                        "Node ID: " + nodeID + "\\nChain: " + manifest.optString("chain_id") +
                        "\nProtocol: " + manifest.optString("protocol") +
                        "\nConsensus: Not running"
                    );

                    select.setEnabled(trusted.isChecked());
                });

            } catch (Exception error) {
                runOnUiThread(() -> {
                    status.setText("Import failed");
                    details.setText(error.getMessage());
                    select.setEnabled(trusted.isChecked());
                });
            }
        }).start();
    }
}
