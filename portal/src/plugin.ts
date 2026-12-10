// What the portal loads for the extension point in public/manifest.json ("exposes": "Navigation"):
// the component it shows (ShellComponent, as the manifest names it) and the page's one route.
import { Routes } from '@angular/router';
import { HomeComponent } from './app/home.component';

export { ShellComponent } from './app/shell.component';

export const routes: Routes = [{ path: '', component: HomeComponent }];
