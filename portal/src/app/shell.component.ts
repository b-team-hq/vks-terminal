import { Component } from '@angular/core';
import { RouterOutlet } from '@angular/router';

/**
 * The component the portal shows for the extension point; the page itself is in its route. The
 * portal gives a plugin's page no margin (it sets .content-area's padding to 0 and leaves spacing
 * to each page), so the page sets its own: the portal's page spacing, as its .page-view does.
 */
@Component({
  selector: 'vks-terminal-shell',
  imports: [RouterOutlet],
  template: `<div class="vks-terminal-page"><router-outlet /></div>`,
  styles: [`.vks-terminal-page { padding: var(--cds-global-layout-space-lg, 24px); }`],
})
export class ShellComponent {}
