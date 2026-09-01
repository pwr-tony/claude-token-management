import GObject from 'gi://GObject';
import St from 'gi://St';
import Gio from 'gi://Gio';
import GLib from 'gi://GLib';
import Clutter from 'gi://Clutter';

import * as Main from 'resource:///org/gnome/shell/ui/main.js';
import * as PanelMenu from 'resource:///org/gnome/shell/ui/panelMenu.js';
import * as PopupMenu from 'resource:///org/gnome/shell/ui/popupMenu.js';

const DBUS_NAME = 'com.orbita.ClaudeTokens';
const DBUS_PATH = '/com/orbita/ClaudeTokens';
const DBUS_INTERFACE = 'com.orbita.ClaudeTokens';

// D-Bus interface XML
const ClaudeTokensIface = `
<node>
    <interface name="com.orbita.ClaudeTokens">
        <method name="GetStatus">
            <arg direction="out" type="d" name="usage_percentage"/>
            <arg direction="out" type="s" name="status"/>
            <arg direction="out" type="s" name="reset_time"/>
            <arg direction="out" type="s" name="time_until_reset"/>
            <arg direction="out" type="x" name="tokens_used"/>
            <arg direction="out" type="x" name="tokens_limit"/>
            <arg direction="out" type="b" name="has_data"/>
        </method>
        <signal name="UsageUpdated">
            <arg type="d" name="percentage"/>
            <arg type="s" name="status"/>
        </signal>
    </interface>
</node>
`;

const ClaudeTokensProxy = Gio.DBusProxy.makeProxyWrapper(ClaudeTokensIface);

// Claude orange color
const CLAUDE_ORANGE = '#da7756';
const WARNING_COLOR = '#f5a623';
const CRITICAL_COLOR = '#e53935';

const ClaudeTokenIndicator = GObject.registerClass(
class ClaudeTokenIndicator extends PanelMenu.Button {
    _init() {
        super._init(0.0, 'Claude Token Monitor');

        // Main container
        this._box = new St.BoxLayout({
            style_class: 'panel-status-menu-box claude-token-box',
        });

        // Claude icon (using a simple circle as placeholder)
        this._icon = new St.Icon({
            icon_name: 'dialog-information-symbolic',
            style_class: 'system-status-icon claude-icon',
        });
        this._box.add_child(this._icon);

        // Progress bar container
        this._progressContainer = new St.BoxLayout({
            style_class: 'claude-progress-container',
            x_align: Clutter.ActorAlign.CENTER,
            y_align: Clutter.ActorAlign.CENTER,
        });

        // Progress bar background
        this._progressBg = new St.Widget({
            style_class: 'claude-progress-bg',
            style: 'background-color: rgba(255,255,255,0.3); border-radius: 3px; width: 40px; height: 8px;',
        });
        this._progressContainer.add_child(this._progressBg);

        // Progress bar fill
        this._progressFill = new St.Widget({
            style_class: 'claude-progress-fill',
            style: `background-color: ${CLAUDE_ORANGE}; border-radius: 3px; height: 8px; width: 0px;`,
        });
        this._progressBg.add_child(this._progressFill);

        this._box.add_child(this._progressContainer);

        // Percentage label
        this._label = new St.Label({
            text: '--',
            y_align: Clutter.ActorAlign.CENTER,
            style_class: 'claude-percentage-label',
            style: 'margin-left: 4px; font-size: 11px;',
        });
        this._box.add_child(this._label);

        this.add_child(this._box);

        // Create popup menu
        this._createMenu();

        // Initialize state
        this._percentage = 0;
        this._status = 'unknown';
        this._resetTime = '';
        this._timeUntilReset = 'N/A';
        this._hasData = false;

        // Connect to D-Bus
        this._proxy = null;
        this._signalId = null;
        this._connectToDBus();

        // Refresh timer
        this._refreshTimeoutId = GLib.timeout_add_seconds(GLib.PRIORITY_DEFAULT, 60, () => {
            this._refresh();
            return GLib.SOURCE_CONTINUE;
        });
    }

    _createMenu() {
        // Status item
        this._statusItem = new PopupMenu.PopupMenuItem('Status: Unknown');
        this._statusItem.sensitive = false;
        this.menu.addMenuItem(this._statusItem);

        // Usage item
        this._usageItem = new PopupMenu.PopupMenuItem('Usage: --');
        this._usageItem.sensitive = false;
        this.menu.addMenuItem(this._usageItem);

        // Reset time item
        this._resetItem = new PopupMenu.PopupMenuItem('Resets in: N/A');
        this._resetItem.sensitive = false;
        this.menu.addMenuItem(this._resetItem);

        this.menu.addMenuItem(new PopupMenu.PopupSeparatorMenuItem());

        // Refresh button
        const refreshItem = new PopupMenu.PopupMenuItem('Refresh');
        refreshItem.connect('activate', () => this._refresh());
        this.menu.addMenuItem(refreshItem);
    }

    _connectToDBus() {
        try {
            this._proxy = new ClaudeTokensProxy(
                Gio.DBus.session,
                DBUS_NAME,
                DBUS_PATH,
                (proxy, error) => {
                    if (error) {
                        console.log(`Claude Tokens: D-Bus connection error: ${error.message}`);
                        this._setNoData();
                        return;
                    }

                    // Connect to signal
                    this._signalId = this._proxy.connectSignal('UsageUpdated',
                        (proxy, sender, [percentage, status]) => {
                            this._updateStatus(percentage, status);
                        }
                    );

                    // Initial fetch
                    this._refresh();
                }
            );
        } catch (e) {
            console.log(`Claude Tokens: Failed to connect to D-Bus: ${e.message}`);
            this._setNoData();
        }
    }

    _refresh() {
        if (!this._proxy) {
            return;
        }

        this._proxy.GetStatusRemote((result, error) => {
            if (error) {
                console.log(`Claude Tokens: GetStatus error: ${error.message}`);
                this._setNoData();
                return;
            }

            const [percentage, status, resetTime, timeUntilReset, tokensUsed, tokensLimit, hasData] = result;

            this._percentage = percentage;
            this._status = status;
            this._resetTime = resetTime;
            this._timeUntilReset = timeUntilReset;
            this._tokensUsed = tokensUsed;
            this._tokensLimit = tokensLimit;
            this._hasData = hasData;

            this._updateUI();
        });
    }

    _updateStatus(percentage, status) {
        this._percentage = percentage;
        this._status = status;
        this._updateUI();
    }

    _setNoData() {
        this._hasData = false;
        this._percentage = 0;
        this._status = 'unknown';
        this._updateUI();
    }

    _updateUI() {
        // Update progress bar
        const width = Math.min(40, Math.max(0, (this._percentage / 100) * 40));
        let color = CLAUDE_ORANGE;

        if (this._status === 'warning') {
            color = WARNING_COLOR;
        } else if (this._status === 'critical') {
            color = CRITICAL_COLOR;
        }

        this._progressFill.style = `background-color: ${color}; border-radius: 3px; height: 8px; width: ${width}px;`;

        // Update label
        if (this._hasData) {
            this._label.text = `${Math.round(this._percentage)}%`;
        } else {
            this._label.text = '--';
        }

        // Update menu items
        this._statusItem.label.text = `Status: ${this._status.charAt(0).toUpperCase() + this._status.slice(1)}`;

        if (this._hasData && this._tokensLimit > 0) {
            const used = this._formatNumber(this._tokensUsed);
            const limit = this._formatNumber(this._tokensLimit);
            this._usageItem.label.text = `Usage: ${used} / ${limit} tokens`;
        } else {
            this._usageItem.label.text = 'Usage: No data';
        }

        this._resetItem.label.text = `Resets in: ${this._timeUntilReset}`;

        // Update tooltip
        if (this._hasData) {
            this.set_accessible_name(`Claude: ${Math.round(this._percentage)}% used, resets in ${this._timeUntilReset}`);
        } else {
            this.set_accessible_name('Claude Token Monitor - No data');
        }
    }

    _formatNumber(num) {
        if (num >= 1000000) {
            return (num / 1000000).toFixed(1) + 'M';
        } else if (num >= 1000) {
            return (num / 1000).toFixed(1) + 'K';
        }
        return num.toString();
    }

    destroy() {
        if (this._refreshTimeoutId) {
            GLib.source_remove(this._refreshTimeoutId);
            this._refreshTimeoutId = null;
        }

        if (this._signalId && this._proxy) {
            this._proxy.disconnectSignal(this._signalId);
            this._signalId = null;
        }

        this._proxy = null;

        super.destroy();
    }
});

export default class ClaudeTokensExtension {
    constructor() {
        this._indicator = null;
    }

    enable() {
        this._indicator = new ClaudeTokenIndicator();
        Main.panel.addToStatusArea('claude-tokens', this._indicator);
    }

    disable() {
        if (this._indicator) {
            this._indicator.destroy();
            this._indicator = null;
        }
    }
}
