import { Component, signal } from '@angular/core';
import { ClusterListComponent, Target } from './cluster-list.component';
import { TerminalViewComponent } from './terminal-view.component';
import { Vcfa } from './vcfa';

/** The cluster list, or the terminal of the cluster the user opened. */
@Component({
  selector: 'vks-terminal-home',
  imports: [ClusterListComponent, TerminalViewComponent],
  // One Vcfa for each visit to the page, shared by the list and the terminal (it reads the
  // plugin's settings once).
  providers: [Vcfa],
  template: `
    @if (open(); as t) {
      <vks-terminal-view [target]="t" (back)="open.set(null)" />
    } @else {
      <vks-terminal-cluster-list (openTerminal)="open.set($event)" />
    }
  `,
})
export class HomeComponent {
  readonly open = signal<Target | null>(null);
}
