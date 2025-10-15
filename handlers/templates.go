package handlers

var homeTemplate string = `<!DOCTYPE html>
<html>
<head>
    <title>Schema Registry Dashboard</title>
    <style>
        :root {
            --primary-color: #4a90e2;
            --primary-dark: #357abd;
            --primary-light: #e8f2f9;
            --secondary-color: #9b59b6;
            --secondary-light: #f5eef8;
            --text-primary: #2c3e50;
            --text-secondary: #546e7a;
            --background-start: #f0f4f8;
            --background-end: #e8f2f9;
            --card-background: #ffffff;
            --shadow-color: rgba(0, 0, 0, 0.1);
            --transition-speed: 0.25s;
            --transition-fast: 0.15s;
            --transition-slow: 0.4s;
            --ease-out: cubic-bezier(0.25, 0.46, 0.45, 0.94);
            --ease-in-out: cubic-bezier(0.4, 0, 0.2, 1);
            --ease-smooth: cubic-bezier(0.23, 1, 0.32, 1);
        }

        body {
            font-family: 'Segoe UI', Arial, sans-serif;
            max-width: 1200px;
            margin: 0 auto;
            padding: 20px;
            background: linear-gradient(to bottom, #1a5fb4, #80bdff, #ffffff);
            color: var(--text-primary);
            line-height: 1.6;
            position: relative;
            min-height: 100vh;
            padding-bottom: 80px;
            opacity: 0;
            animation: fadeInBody 0.4s var(--ease-smooth) forwards;
            will-change: opacity, transform;
        }

        @keyframes fadeInBody {
            from {
                opacity: 0;
                transform: translate3d(0, 10px, 0);
            }
            to {
                opacity: 1;
                transform: translate3d(0, 0, 0);
            }
        }

        h1 {
            text-align: center;
            margin-bottom: 30px;
            font-size: 2.5em;
            text-shadow: 2px 2px 4px var(--shadow-color);
            font-weight: 800;
            letter-spacing: -0.5px;
            display: inline-block;
            background-color: var(--primary-light);
            color: var(--primary-dark);
            padding: 10px 25px;
            border-radius: 25px;
            box-shadow: 0 4px 6px var(--shadow-color);
        }

        .header-container {
            text-align: center;
            margin-bottom: 30px;
            padding: 20px;
            background: rgba(255, 255, 255, 0.9);
            border-radius: 15px;
            box-shadow: 0 4px 6px var(--shadow-color);
            backdrop-filter: blur(10px);
            opacity: 0;
            transform: translate3d(0, -20px, 0);
            animation: slideInHeader 0.5s var(--ease-smooth) 0.1s forwards;
            will-change: opacity, transform;
        }

        @keyframes slideInHeader {
            from {
                opacity: 0;
                transform: translate3d(0, -20px, 0);
            }
            to {
                opacity: 1;
                transform: translate3d(0, 0, 0);
            }
        }

        .header-image, .footer-image, .slack-image, .github-image {
            display: none;
        }

        .header-subtitle {
            color: var(--text-secondary);
            font-size: 1.1em;
            margin-top: 10px;
            font-weight: 500;
        }

        .header-stats {
            display: flex;
            justify-content: center;
            gap: 20px;
            margin-top: 20px;
            flex-wrap: wrap;
        }

        .stat-item {
            background: var(--primary-light);
            padding: 10px 20px;
            border-radius: 20px;
            color: var(--primary-dark);
            font-weight: 600;
            display: flex;
            align-items: center;
            gap: 8px;
            box-shadow: 0 2px 4px var(--shadow-color);
            transition: all var(--transition-speed) ease;
        }

        .slack-button {
            padding: 8px 20px;
            cursor: pointer;
            transition: transform var(--transition-speed) ease;
            display: inline-block;
            background-color: var(--primary-light);
            color: var(--primary-dark);
            border-radius: 20px;
            box-shadow: 0 2px 4px var(--shadow-color);
            text-decoration: none;
            font-weight: 600;
        }

        .slack-button:hover {
            transform: scale(1.05);
        }

        .slack-button img {
            height: 40px;
            width: auto;
        }

        .github-button {
            padding: 8px 20px;
            cursor: pointer;
            transition: transform var(--transition-speed) ease;
            display: inline-block;
            background-color: var(--primary-light);
            color: var(--primary-dark);
            border-radius: 20px;
            box-shadow: 0 2px 4px var(--shadow-color);
            text-decoration: none;
            font-weight: 600;
        }

        .github-button:hover {
            transform: scale(1.05);
        }

        .github-button img {
            height: 40px;
            width: auto;
        }

        .stat-item:hover {
            transform: translate3d(0, -2px, 0) scale(1.01);
            transition: transform var(--transition-fast) var(--ease-smooth);
        }

        .stat-icon {
            font-size: 1.2em;
            width: 24px;
            height: 24px;
            object-fit: contain;
        }

        .subject-card {
            background-color: var(--card-background);
            border: none;
            padding: 25px;
            margin: 20px 0;
            border-radius: 12px;
            box-shadow: 0 4px 6px var(--shadow-color);
            transition: transform var(--transition-fast) var(--ease-smooth);
            position: relative;
            overflow: hidden;
            backdrop-filter: blur(10px);
            background: rgba(255, 255, 255, 0.95);
            display: flex;
            flex-direction: column;
            justify-content: space-between;
            opacity: 0;
            transform: translate3d(0, 20px, 0);
            animation: slideInCard 0.4s var(--ease-smooth) forwards;
            will-change: opacity, transform;
        }

        .subject-card:nth-child(1) { animation-delay: 0.1s; }
        .subject-card:nth-child(2) { animation-delay: 0.15s; }
        .subject-card:nth-child(3) { animation-delay: 0.2s; }
        .subject-card:nth-child(4) { animation-delay: 0.25s; }
        .subject-card:nth-child(5) { animation-delay: 0.3s; }
        .subject-card:nth-child(n+6) { animation-delay: 0.35s; }

        @keyframes slideInCard {
            from {
                opacity: 0;
                transform: translate3d(0, 20px, 0);
            }
            to {
                opacity: 1;
                transform: translate3d(0, 0, 0);
            }
        }

        .subject-card::before {
            content: '';
            position: absolute;
            top: 0;
            left: 0;
            width: 4px;
            height: 100%;
            background: linear-gradient(to bottom, var(--primary-color), var(--secondary-color));
            opacity: 0;
            transition: opacity var(--transition-speed) ease;
        }

        .subject-card:hover {
            transform: translate3d(0, -4px, 0) scale(1.01);
            transition: transform var(--transition-fast) var(--ease-smooth);
        }

        .subject-card:hover::before {
            opacity: 1;
        }

        .subject-name {
            font-weight: 600;
            color: var(--primary-color);
            font-size: 1.4em;
            margin-bottom: 15px;
            display: flex;
            align-items: center;
        }

        .subject-emoji {
            margin-right: 10px;
            font-size: 1.2em;
        }

        .property {
            margin: 12px 0;
            color: var(--text-secondary);
            display: flex;
            align-items: center;
            position: relative;
        }

        .property-label {
            font-weight: 600;
            color: var(--primary-dark);
            min-width: 150px;
            padding: 5px 10px;
            background-color: var(--primary-light);
            border-radius: 4px;
            margin-right: 10px;
        }

        .property-value {
            display: flex;
            align-items: center;
            gap: 8px;
        }

        .icon-badge {
            display: inline-flex;
            align-items: center;
            padding: 4px 8px;
            border-radius: 12px;
            font-size: 0.9em;
            font-weight: 600;
            gap: 4px;
            box-shadow: 0 1px 3px rgba(0, 0, 0, 0.1);
        }

        .icon-badge-true {
            background-color: #e8f5e9;
            color: #2ecc71;
            border: 1px solid #2ecc71;
        }

        .icon-badge-false {
            background-color: #ffebee;
            color: #e74c3c;
            border: 1px solid #e74c3c;
        }

        .icon-badge-backward {
            background-color: #fff3e0;
            color: #f39c12;
            border: 1px solid #f39c12;
        }

        .icon-badge-forward {
            background-color: #e3f2fd;
            color: #3498db;
            border: 1px solid #3498db;
        }

        .icon-badge-full {
            background-color: #f3e5f5;
            color: #9b59b6;
            border: 1px solid #9b59b6;
        }

        .icon-badge-type {
            background-color: #f3e5f5;
            color: #9b59b6;
            border: 1px solid #9b59b6;
        }

        .icon-badge-none {
            background-color: #eceff1;
            color: #95a5a6;
            border: 1px solid #bdc3c7;
        }
        
        .icon-badge-warning {
            background-color: #fff3e0;
            color: #f39c12;
            border: 1px solid #f39c12;
        }
        
        .icon-badge-id {
            background-color: #e3f2fd;
            color: #3498db;
            border: 1px solid #3498db;
        }
        
        .icon-badge-version {
            background-color: #e3f2fd;
            color: #3498db;
            border: 1px solid #3498db;
        }
        
        .icon-badge-subject {
            background-color: #f3e5f5;
            color: #9b59b6;
            display: inline-flex;
            align-items: center;
            padding: 4px 8px;
            border-radius: 12px;
            font-size: 0.9em;
            font-weight: 600;
            gap: 4px;
            box-shadow: 0 2px 4px rgba(155, 89, 182, 0.2);
            border: 1px solid #9b59b6;
        }

        .icon {
            font-size: 1.2em;
        }

        .icon-true {
            color: #2ecc71;
        }

        .icon-false {
            color: #e74c3c;
        }

        .icon-backward {
            color: #f39c12;
        }

        .icon-forward {
            color: #3498db;
        }

        .icon-full {
            color: #9b59b6;
        }

        .icon-none {
            color: #95a5a6;
        }

        .alias-list {
            display: flex;
            flex-wrap: wrap;
            gap: 8px;
        }

        .alias-tag {
            background-color: var(--secondary-light);
            padding: 4px 8px;
            border-radius: 12px;
            color: var(--secondary-color);
            font-size: 0.9em;
            font-weight: 600;
            display: inline-flex;
            align-items: center;
            gap: 4px;
            transition: all var(--transition-speed) ease;
        }

        .alias-tag:hover {
            transform: scale(1.05);
            box-shadow: 0 2px 4px var(--shadow-color);
        }

        button {
            background: linear-gradient(135deg, var(--primary-color), var(--primary-dark));
            color: white;
            border: none;
            padding: 12px 24px;
            border-radius: 25px;
            cursor: pointer;
            font-size: 1em;
            font-weight: 600;
            transition: all var(--transition-speed) ease;
            box-shadow: 0 2px 4px var(--shadow-color);
            margin: 10px 0;
            display: block;
            margin-left: auto;
        }

        button:hover {
            transform: translateY(-2px);
            box-shadow: 0 4px 8px var(--shadow-color);
        }

        button:active {
            transform: translateY(0);
        }

        .search-container {
            margin-bottom: 30px;
            text-align: center;
            position: relative;
            display: flex;
            flex-direction: column;
            align-items: center;
            width: 100%;
        }

        .subject-counter {
            background: var(--primary-light);
            padding: 10px 20px;
            border-radius: 20px;
            color: var(--primary-dark);
            font-weight: 600;
            display: inline-flex;
            align-items: center;
            gap: 8px;
            box-shadow: 0 2px 4px var(--shadow-color);
            margin-bottom: 15px;
        }

        .search-input {
            width: 80%;
            padding: 15px 20px;
            font-size: 16px;
            border: 2px solid var(--primary-light);
            border-radius: 25px;
            outline: none;
            transition: transform var(--transition-fast) var(--ease-smooth), width var(--transition-speed) var(--ease-smooth);
            background-color: var(--card-background);
            box-shadow: 0 2px 4px var(--shadow-color);
            opacity: 0;
            transform: translate3d(0, 15px, 0);
            animation: slideInSearch 0.4s var(--ease-smooth) 0.2s forwards;
            will-change: opacity, transform;
        }

        @keyframes slideInSearch {
            from {
                opacity: 0;
                transform: translate3d(0, 15px, 0);
            }
            to {
                opacity: 1;
                transform: translate3d(0, 0, 0);
            }
        }

        .search-input:focus {
            border-color: var(--primary-color);
            box-shadow: 0 4px 12px rgba(33, 150, 243, 0.2);
            width: 85%;
            transform: translate3d(0, 0, 0) scale(1.01);
            transition: transform var(--transition-fast) var(--ease-smooth), width var(--transition-speed) var(--ease-smooth);
        }

        .search-input::placeholder {
            color: var(--text-secondary);
        }

        .no-results {
            text-align: center;
            padding: 40px 20px;
            color: var(--text-secondary);
            font-family: monospace;
            white-space: pre;
            line-height: 1.2;
            background: var(--card-background);
            border-radius: 12px;
            box-shadow: 0 4px 6px var(--shadow-color);
            margin: 20px auto;
            max-width: 600px;
        }

        .no-results-text {
            margin-top: 20px;
            font-family: 'Segoe UI', Arial, sans-serif;
            color: var(--primary-color);
            font-size: 1.2em;
        }

        .hidden {
            display: none;
            opacity: 0;
            transform: translateY(20px);
            transition: all var(--transition-speed) var(--ease-out);
        }

        .fade-in {
            animation: fadeIn 0.3s var(--ease-smooth) forwards;
        }

        .fade-out {
            animation: fadeOut 0.2s var(--ease-smooth) forwards;
        }

        @keyframes fadeIn {
            from {
                opacity: 0;
                transform: translate3d(0, 8px, 0);
            }
            to {
                opacity: 1;
                transform: translate3d(0, 0, 0);
            }
        }

        @keyframes fadeOut {
            from {
                opacity: 1;
                transform: translate3d(0, 0, 0);
            }
            to {
                opacity: 0;
                transform: translate3d(0, -8px, 0);
            }
        }

        @media (max-width: 768px) {
            body {
                padding: 15px;
            }

            .subject-card {
                padding: 20px;
            }

            .property {
                flex-direction: column;
                align-items: flex-start;
            }

            .property-label {
                margin-bottom: 5px;
            }

            .search-input {
                width: 90%;
            }

            .search-input:focus {
                width: 95%;
            }
        }

        .footer {
            position: fixed;
            bottom: 0;
            left: 0;
            right: 0;
            text-align: center;
            padding: 10px;
            background: #ffffff;
            box-shadow: 0 -2px 10px rgba(0, 0, 0, 0.05);
            z-index: 100;
        }

        .footer-image {
            max-width: 100%;
            height: auto;
            display: block;
            margin: 0 auto;
            width: 300px;
        }

        .back-button {
            background: linear-gradient(135deg, var(--primary-color), var(--primary-dark));
            color: white;
            border: none;
            padding: 8px 20px;
            border-radius: 25px;
            cursor: pointer;
            font-size: 1em;
            font-weight: 600;
            transition: all var(--transition-speed) ease;
            box-shadow: 0 2px 4px var(--shadow-color);
            text-decoration: none;
            position: fixed;
            bottom: 20px;
            left: 20px;
            z-index: 1000;
        }
        .test-button {
            display: inline-block;
            background: linear-gradient(135deg, var(--primary-color), var(--primary-dark));
            color: white;
            border: none;
            padding: 12px 24px;
            border-radius: 25px;
            cursor: pointer;
            font-size: 1em;
            font-weight: 600;
            transition: all var(--transition-speed) ease;
            box-shadow: 0 2px 4px var(--shadow-color);
            text-decoration: none;
            margin: 0;  /* remove any margin */
            white-space: nowrap;  /* prevents text wrapping */
            margin-left: 0 !important;  /* force left alignment */
            margin-right: auto;  /* pushes the button to the left */
        }
        .icon-badge-text {
            margin-left: 4px;
        }

        /* Added footer p style */
        .footer p {
            display: inline-block;
            background-color: var(--primary-light);
            color: var(--primary-dark);
            padding: 8px 20px;
            border-radius: 20px;
            box-shadow: 0 2px 4px var(--shadow-color);
            margin: 0; /* Reset default margin */
        }

        .test-json-label {
            display: block;
            margin-bottom: 12px;
        }

        .test-buttons-container {
            display: flex;
            justify-content: flex-start;
            width: 100%;
            margin-top: auto;          /* Add this to push it to the bottom */
            padding-top: 20px;         /* Add some space from the content above */
        }

        .left-button, .right-button {
            flex: 1;
        }

        .test-button {
            display: inline-block;
            background: linear-gradient(135deg, var(--primary-color), var(--primary-dark));
            color: white;
            border: none;
            padding: 12px 24px;
            border-radius: 25px;
            cursor: pointer;
            font-size: 1em;
            font-weight: 600;
            transition: all var(--transition-speed) ease;
            box-shadow: 0 2px 4px var(--shadow-color);
            text-decoration: none;
            margin: 0;
            white-space: nowrap;
            margin-left: 0 !important;
        }

        .test-button:hover {
            transform: translateY(-2px);
            box-shadow: 0 4px 8px var(--shadow-color);
        }

        .test-button:active {
            transform: translateY(0);
        }

        .test-button:first-child {
            margin-right: auto;
        }

        .test-button:last-child {
            margin-left: auto;
        }

        .left-button, .right-button {
            margin-bottom: 15px;
        }
    </style>
</head>
<body>
    <div class="header-container">
        <h1>✨ Kafka Schema & Payload Validator ✨</h1>
        <div class="header-stats">
            <a href="https://slack.com" target="_blank" class="slack-button" style="padding: 8px 20px; cursor: pointer; transition: all 0.3s ease; display: inline-block; background-color: #e8f2f9; color: #357abd; border-radius: 20px; box-shadow: 0 2px 4px rgba(0, 0, 0, 0.1); text-decoration: none; font-weight: 600; margin: 0 5px;">🔗 Slack</a>
            <a href="https://www.lemonde.fr" target="_blank" class="github-button" style="padding: 8px 20px; cursor: pointer; transition: all 0.3s ease; display: inline-block; background-color: #e8f2f9; color: #357abd; border-radius: 20px; box-shadow: 0 2px 4px rgba(0, 0, 0, 0.1); text-decoration: none; font-weight: 600; margin: 0 5px;">🐙 GitHub</a>
        </div>
    </div>
    <div class="search-container">
        <div class="subject-counter">
            <span class="stat-icon">📊</span>
            <span>{{len .Configs}} Subjects registered in the current cluster</span>
        </div>
        <input type="text" id="searchInput" class="search-input" placeholder="Search subjects... 👀" onkeyup="filterSubjects()">
    </div>

    <!-- Global Config Card -->
    <div id="globalConfig" class="subject-card global-config">
        <div class="subject-name">
            <span class="subject-emoji">🌍</span>
            {{.GlobalConfig.Name}}
        </div>
        <div class="property">
            <span class="property-label">Normalize:</span>
            <div class="property-value">
                {{with .GlobalConfig.Normalize}}
                    {{if .}}
                        <span class="icon-badge icon-badge-true">✅ True</span>
                    {{else}}
                        <span class="icon-badge icon-badge-false">❌ False</span>
                    {{end}}
                {{else}}
                    <span class="icon-badge icon-badge-none">⚠️ Not Set</span>
                {{end}}
            </div>
        </div>
        <div class="property">
            <span class="property-label">Compatibility Level:</span>
            <div class="property-value">
                {{if eq .GlobalConfig.CompatibilityLevel "BACKWARD"}}
                    <span class="icon-badge icon-badge-backward">⏮️ Backward</span>
                {{else if eq .GlobalConfig.CompatibilityLevel "BACKWARD_TRANSITIVE"}}
                    <span class="icon-badge icon-badge-backward">⏮️ Backward Transitive</span>
                {{else if eq .GlobalConfig.CompatibilityLevel "FORWARD"}}
                    <span class="icon-badge icon-badge-forward">⏭️ Forward</span>
                {{else if eq .GlobalConfig.CompatibilityLevel "FULL"}}
                    <span class="icon-badge icon-badge-full">🔄 Full</span>
                {{else if eq .GlobalConfig.CompatibilityLevel "NONE"}}
                    <span class="icon-badge icon-badge-none">🚫 None</span>
                {{else}}
                    <span class="icon-badge icon-badge-none">❓ {{.GlobalConfig.CompatibilityLevel}}</span>
                {{end}}
            </div>
        </div>
        <div class="property">
            <span class="property-label">Aliases:</span>
            <div class="alias-list">
                <span class="alias-tag">{{.GlobalConfig.Alias}}</span>
            </div>
        </div>
    </div>

    <!-- Subject Configs -->
    <div id="subjectConfigs">
        {{range .Configs}}
        <div class="subject-card" data-name="{{.GetName}}">
            <div class="subject-name">
                <span class="subject-emoji"></span>
                {{.GetName}}
            </div>
            {{if eq (printf "%T" .) "types.SubjectConfig"}}
            <div class="property">
                <span class="property-label">Normalize:</span>
                <div class="property-value">
                    {{with .Normalize}}
                        {{if .}}
                            <span class="icon-badge icon-badge-true">✅ True</span>
                        {{else}}
                            <span class="icon-badge icon-badge-false">❌ False</span>
                        {{end}}
                    {{else}}
                        <span class="icon-badge icon-badge-none">⚠️ Not Set</span>
                    {{end}}
                </div>
            </div>
            <div class="property">
                <span class="property-label">Compatibility Level:</span>
                <div class="property-value">
                    {{if eq .CompatibilityLevel "BACKWARD"}}
                        <span class="icon-badge icon-badge-backward">⏮️ Backward</span>
                    {{else if eq .CompatibilityLevel "BACKWARD_TRANSITIVE"}}
                        <span class="icon-badge icon-badge-backward">⏮️ Backward Transitive</span>
                    {{else if eq .CompatibilityLevel "FORWARD"}}
                        <span class="icon-badge icon-badge-forward">⏭️ Forward</span>
                    {{else if eq .CompatibilityLevel "FULL"}}
                        <span class="icon-badge icon-badge-full">🔄 Full</span>
                    {{else if eq .CompatibilityLevel "NONE"}}
                        <span class="icon-badge icon-badge-none">🚫 None</span>
                    {{else}}
                        <span class="icon-badge icon-badge-none">❓ {{.CompatibilityLevel}}</span>
                    {{end}}
                </div>
            </div>
            <div class="property">
                <span class="property-label">Aliases:</span>
                <div class="alias-list">
                    <span class="alias-tag">{{.Alias}}</span>
                </div>
            </div>
            {{else}}
            <div class="property">
                <span class="property-label">Status:</span>
                <div class="property-value">
                    <span class="icon-badge icon-badge-none">⚠️ Using Global Default</span>
                </div>
            </div>
            <div class="property">
                <span class="property-label">Global Compatibility Level:</span>
                <div class="property-value">
                    {{if eq $.GlobalConfig.CompatibilityLevel "BACKWARD"}}
                        <span class="icon-badge icon-badge-backward">⏮️ Backward</span>
                    {{else if eq $.GlobalConfig.CompatibilityLevel "BACKWARD_TRANSITIVE"}}
                        <span class="icon-badge icon-badge-backward">⏮️ Backward Transitive</span>
                    {{else if eq $.GlobalConfig.CompatibilityLevel "FORWARD"}}
                        <span class="icon-badge icon-badge-forward">⏭️ Forward</span>
                    {{else if eq $.GlobalConfig.CompatibilityLevel "FULL"}}
                        <span class="icon-badge icon-badge-full">🔄 Full</span>
                    {{else if eq $.GlobalConfig.CompatibilityLevel "NONE"}}
                        <span class="icon-badge icon-badge-none">🚫 None</span>
                    {{else}}
                        <span class="icon-badge icon-badge-none">❓ {{$.GlobalConfig.CompatibilityLevel}}</span>
                    {{end}}
                </div>
            </div>
            <div class="property">
                <span class="property-label">Global Normalize:</span>
                <div class="property-value">
                    {{with $.GlobalConfig.Normalize}}
                        {{if .}}
                            <span class="icon-badge icon-badge-true">✅ True</span>
                        {{else}}
                            <span class="icon-badge icon-badge-false">❌ False</span>
                        {{end}}
                    {{else}}
                        <span class="icon-badge icon-badge-none">⚠️ Not Set</span>
                    {{end}}
                </div>
            </div>
            {{end}}
            <div class="test-buttons-container">
                <button class="test-button" onclick="viewSchema('{{.GetName}}')">View Schema</button>
            </div>
        </div>
        {{end}}
    </div>

    <div id="no-results" class="no-results hidden">
        <pre>
    ╔══════════════════════════════════════╗
    ║  ¯\_(ツ)_/¯                          ║
    ║                                     ║
    ║  No subjects found! 🔍               ║
    ║                                     ║
    ║  Try a different search term        ║
    ║                                     ║
    ║  (｡•́︿•̀｡)                           ║
    ╚══════════════════════════════════════╝
        </pre>
    </div>

    <div class="footer">
        <p>🚀 Global Commerce - Vidar</p>
    </div>

    <script>
        const subjectEmojis = [
            '📋', '📝', '📄', '📑', '📒', '📓', '📔', '📕', '📗', '📘',
            '📙', '📚', '📖', '📗', '📘', '📙', '📚', '📖', '📗', '📘',
            '📙', '📚', '📖', '📗', '📘', '📙', '📚', '📖', '📗', '📘',
            '📙', '📚', '📖', '📗', '📘', '📙', '📚', '📖', '📗', '📘',
            '📙', '📚', '📖', '📗', '📘', '📙', '📚', '📖', '📗', '📘',
            '📙', '📚', '📖', '📗', '📘', '📙', '📚', '📖', '📗', '📘',
            '📙', '📚', '📖', '📗', '📘', '📙', '📚', '📖', '📗', '📘',
            '📙', '📚', '📖', '📗', '📘', '📙', '📚', '📖', '📗', '📘',
            '📙', '📚', '📖', '📗', '📘', '📙', '📚', '📖', '📗', '📘',
            '📙', '📚', '📖', '📗', '📘', '📙', '📚', '📖', '📗', '📘'
        ];

        function getRandomEmoji() {
            const randomIndex = Math.floor(Math.random() * subjectEmojis.length);
            return subjectEmojis[randomIndex];
        }

        function viewSchema(topicName) {
            window.location.href = '/schema/?topic=' + encodeURIComponent(topicName);
        }

        function filterSubjects() {
            const input = document.getElementById('searchInput');
            const filter = input.value.toUpperCase();
            const subjectConfigs = document.getElementById('subjectConfigs');
            const globalConfig = document.getElementById('globalConfig');
            const cards = subjectConfigs.getElementsByClassName('subject-card');
            const noResults = document.getElementById('no-results');
            let visibleCount = 0;
            
            // Add fade-out animation to current visible elements
            if (subjectConfigs.style.display !== 'none') {
                subjectConfigs.classList.add('fade-out');
            }
            if (!noResults.classList.contains('hidden')) {
                noResults.classList.add('fade-out');
            }
            
            // Hide subjects container by default
            setTimeout(() => {
                subjectConfigs.style.display = 'none';
                subjectConfigs.classList.remove('fade-out');
                noResults.classList.add('hidden');
                noResults.classList.remove('fade-out');
            }, 200);
            
            if (filter === '') {
                // If no search term, only show global config
                setTimeout(() => {
                    globalConfig.style.display = 'block';
                    globalConfig.classList.add('fade-in');
                }, 200);
                return;
            }

            // If there's a search term, hide global config and show subjects container
            globalConfig.style.display = 'none';
            
            setTimeout(() => {
                subjectConfigs.style.display = 'block';
                subjectConfigs.classList.add('fade-in');
                
                for (let i = 0; i < cards.length; i++) {
                    const subjectName = cards[i].querySelector('.subject-name');
                    if (subjectName) {
                        const txtValue = subjectName.textContent || subjectName.innerText;
                        if (txtValue.toUpperCase().indexOf(filter) > -1) {
                            cards[i].style.display = '';
                            cards[i].classList.add('fade-in');
                            visibleCount++;
                        } else {
                            cards[i].style.display = 'none';
                            cards[i].classList.remove('fade-in');
                        }
                    }
                }

                if (visibleCount === 0) {
                    noResults.classList.remove('hidden');
                    noResults.classList.add('fade-in');
                } else {
                    noResults.classList.add('hidden');
                    noResults.classList.remove('fade-in');
                }
            }, 200);
        }

        // Call filterSubjects on page load to set initial state
        document.addEventListener('DOMContentLoaded', function() {
            filterSubjects();
            const subjectCards = document.querySelectorAll('.subject-card:not(.global-config)');
            subjectCards.forEach(card => {
                const emojiSpan = card.querySelector('.subject-emoji');
                if (emojiSpan) {
                    emojiSpan.textContent = getRandomEmoji();
                }
            });
        });
    </script>
</body>
</html>`

var schemaTemplate string = `<!DOCTYPE html>
<html>
<head>
    <title>Schema Viewer - {{.SubjectName}}</title>
    <style>
        :root {
            --primary-color: #4a90e2;
            --primary-dark: #357abd;
            --primary-light: #e8f2f9;
            --secondary-color: #9b59b6;
            --secondary-light: #f5eef8;
            --text-primary: #2c3e50;
            --text-secondary: #546e7a;
            --background-start: #f0f4f8;
            --background-end: #e8f2f9;
            --card-background: #ffffff;
            --shadow-color: rgba(0, 0, 0, 0.1);
            --transition-speed: 0.25s;
            --transition-fast: 0.15s;
            --transition-slow: 0.4s;
            --ease-out: cubic-bezier(0.25, 0.46, 0.45, 0.94);
            --ease-in-out: cubic-bezier(0.4, 0, 0.2, 1);
            --ease-smooth: cubic-bezier(0.23, 1, 0.32, 1);
        }

        body {
            font-family: 'Segoe UI', Arial, sans-serif;
            max-width: 1200px;
            margin: 0 auto;
            padding: 20px;
            background: linear-gradient(to bottom, #1a5fb4, #80bdff, #ffffff);
            color: var(--text-primary);
            line-height: 1.6;
            min-height: 100vh;
            position: relative;
            padding-bottom: 80px;
            opacity: 0;
            animation: fadeInBody 0.4s var(--ease-smooth) forwards;
            will-change: opacity, transform;
        }

        @keyframes fadeInBody {
            from {
                opacity: 0;
                transform: translate3d(0, 10px, 0);
            }
            to {
                opacity: 1;
                transform: translate3d(0, 0, 0);
            }
        }
        .test-buttons-container {
            display: flex;
            justify-content: space-between;
            width: 100%;
            margin-bottom: 20px;
            gap: 20px;
        }

        .header-container {
            text-align: center;
            margin-bottom: 30px;
            padding: 20px;
            background: rgba(255, 255, 255, 0.9);
            border-radius: 15px;
            box-shadow: 0 4px 6px var(--shadow-color);
            backdrop-filter: blur(10px);
            position: relative;
            opacity: 0;
            transform: translate3d(0, -20px, 0);
            animation: slideInHeader 0.5s var(--ease-smooth) 0.1s forwards;
            will-change: opacity, transform;
        }

        @keyframes slideInHeader {
            from {
                opacity: 0;
                transform: translate3d(0, -20px, 0);
            }
            to {
                opacity: 1;
                transform: translate3d(0, 0, 0);
            }
        }

        .header-image, .footer-image, .slack-image, .github-image {
            display: none;
        }

        h1 {
            text-align: center;
            margin: 20px 0;
            font-size: 2.5em;
            text-shadow: 2px 2px 4px var(--shadow-color);
            font-weight: 800;
            letter-spacing: -0.5px;
            display: inline-block;
            background-color: var(--primary-light);
            color: var(--primary-dark);
            padding: 10px 25px;
            border-radius: 25px;
            box-shadow: 0 4px 6px var(--shadow-color);
        }

        .button-container {
            display: flex;
            justify-content: space-between;
            margin-bottom: 20px;
        }

        .back-button {
            background: linear-gradient(135deg, var(--primary-color), var(--primary-dark));
            color: white;
            border: none;
            padding: 8px 20px;
            border-radius: 25px;
            cursor: pointer;
            font-size: 1em;
            font-weight: 600;
            transition: all var(--transition-speed) ease;
            box-shadow: 0 2px 4px var(--shadow-color);
            text-decoration: none;
            position: fixed;
            bottom: 20px;
            left: 20px;
            z-index: 1000;
        }

        .back-button:hover {
            transform: translateY(-2px);
            box-shadow: 0 4px 8px var(--shadow-color);
        }

        .back-button:active {
            transform: translateY(0);
        }

        .test-button {
            background: linear-gradient(135deg, var(--primary-color), var(--primary-dark));
            color: white;
            border: none;
            padding: 12px 24px;
            border-radius: 25px;
            cursor: pointer;
            font-size: 1em;
            font-weight: 600;
            transition: transform var(--transition-fast) var(--ease-smooth);
            box-shadow: 0 2px 4px var(--shadow-color);
            margin-bottom: 25px;
            position: relative;
            overflow: hidden;
        }

        .test-button::before {
            content: '';
            position: absolute;
            top: 0;
            left: -100%;
            width: 100%;
            height: 100%;
            background: linear-gradient(90deg, transparent, rgba(255,255,255,0.2), transparent);
            transition: left 0.4s var(--ease-smooth);
        }

        .test-button:hover::before {
            left: 100%;
        }

        .back-button:hover, .test-button:hover {
            transform: translate3d(0, -2px, 0) scale(1.01);
            transition: transform var(--transition-fast) var(--ease-smooth);
        }

        .back-button:active, .test-button:active {
            transform: translateY(0);
        }

        .schema-card {
            background: white;
            border-radius: 8px;
            padding: 20px;
            margin: 20px 0;
            box-shadow: 0 2px 4px rgba(0,0,0,0.1);
            position: relative;
            display: flex;
            flex-direction: column;
            transition: transform var(--transition-fast) var(--ease-smooth);
            opacity: 0;
            transform: translate3d(0, 20px, 0);
            animation: slideInCard 0.4s var(--ease-smooth) forwards;
            will-change: opacity, transform;
        }

        .schema-card:nth-child(1) { animation-delay: 0.2s; }
        .schema-card:nth-child(2) { animation-delay: 0.25s; }
        .schema-card:nth-child(3) { animation-delay: 0.3s; }
        .schema-card:nth-child(n+4) { animation-delay: 0.35s; }

        @keyframes slideInCard {
            from {
                opacity: 0;
                transform: translate3d(0, 20px, 0);
            }
            to {
                opacity: 1;
                transform: translate3d(0, 0, 0);
            }
        }

        .schema-card:hover {
            transform: translate3d(0, -3px, 0) scale(1.005);
            transition: transform var(--transition-fast) var(--ease-smooth);
        }
        .schema-content {
            background: #f8f8f8;
            padding: 15px;
            border-radius: 4px;
            white-space: pre-wrap;
            font-family: monospace;
            overflow-x: auto;
            margin: 0 15px;          /* Add horizontal margin */
            width: calc(100% - 30px);  /* Full width minus margins */
            box-sizing: border-box;    /* Include padding in width calculation */
        }
        .schema-content pre {
            margin: 0;
            padding: 0;
            white-space: pre-wrap;
            word-wrap: break-word;
            font-family: 'Consolas', 'Monaco', 'Courier New', monospace;
            font-size: 14px;
            line-height: 1.5;
        }

        .property {
            margin: 12px 0;
            color: var(--text-secondary);
            display: flex;
            align-items: flex-start;  /* Change from center to flex-start */
        }

        .property-label {
            font-weight: 600;
            color: var(--primary-dark);
            min-width: 150px;
            padding: 5px 10px;
            background-color: var(--primary-light);
            border-radius: 4px;
            margin-right: 10px;
            margin-top: 0;           /* Add this to ensure top alignment */
        }
                /* Specific alignment for schema content container */
        .property:has(.schema-content) {
            align-items: flex-start;  /* Ensure top alignment */
        }

        .property:has(.schema-content) .property-label {
            margin-top: 0;           /* Ensure label starts at the top */
        }   
        .property-value {
            display: flex;
            align-items: center;
            gap: 8px;
        }

        .icon-badge {
            display: inline-flex;
            align-items: center;
            padding: 4px 8px;
            border-radius: 12px;
            font-size: 0.9em;
            font-weight: 600;
            gap: 4px;
            box-shadow: 0 1px 3px rgba(0, 0, 0, 0.1);
        }

        .icon-badge-version {
            background-color: #e3f2fd;
            color: #3498db;
        }

        .icon-badge-id {
            background-color: #e8f5e9;
            color: #2ecc71;
        }

        .icon-badge-type {
            background-color: #fff3e0;
            color: #f39c12;
        }

        .icon-badge-subject {
            background-color: #f3e5f5;
            color: #9b59b6;
            display: inline-flex;
            align-items: center;
            padding: 4px 8px;
            border-radius: 12px;
            font-size: 0.9em;
            font-weight: 600;
            gap: 4px;
            box-shadow: 0 2px 4px rgba(155, 89, 182, 0.2);
        }

        .footer {
            position: fixed;
            bottom: 0;
            left: 0;
            right: 0;
            text-align: center;
            padding: 10px;
            background: #ffffff;
            box-shadow: 0 -2px 10px rgba(0, 0, 0, 0.05);
            z-index: 100;
        }

        .footer-image {
            max-width: 100%;
            height: auto;
            display: block;
            margin: 0 auto;
            width: 300px;
        }

        /* Added footer p style */
        .footer p {
            display: inline-block;
            background-color: var(--primary-light);
            color: var(--primary-dark);
            padding: 8px 20px;
            border-radius: 20px;
            box-shadow: 0 2px 4px var(--shadow-color);
            margin: 0; /* Reset default margin */
        }
        .slack-button {
            padding: 8px 20px;
            cursor: pointer;
            transition: transform var(--transition-speed) ease;
            display: inline-block;
            background-color: var(--primary-light);
            color: var(--primary-dark);
            border-radius: 20px;
            box-shadow: 0 2px 4px var(--shadow-color);
            text-decoration: none;
            font-weight: 600;
        }

        .slack-button:hover {
            transform: scale(1.05);
        }

        .slack-button img {
            height: 40px;
        }
        .github-button {
            padding: 8px 20px;
            cursor: pointer;
            transition: transform var(--transition-speed) ease;
            display: inline-block;
            background-color: var(--primary-light);
            color: var(--primary-dark);
            border-radius: 20px;
            box-shadow: 0 2px 4px var(--shadow-color);
            text-decoration: none;
            font-weight: 600;
        }

        .github-button:hover {
            transform: scale(1.05);
        }

        .github-button img {
            height: 40px;
            width: auto;
        }

    </style>
</head>
<body>
    <div class="header-container">
        <a href="/" class="back-button">Back to Dashboard</a>
        <h1>✨ Kafka Schema & Payload Validator ✨</h1>
        <div class="header-stats">
            <a href="https://slack.com" target="_blank" class="slack-button" style="padding: 8px 20px; cursor: pointer; transition: all 0.3s ease; display: inline-block; background-color: #e8f2f9; color: #357abd; border-radius: 20px; box-shadow: 0 2px 4px rgba(0, 0, 0, 0.1); text-decoration: none; font-weight: 600; margin: 0 5px;">🔗 Slack</a>
            <a href="https://www.lemonde.fr" target="_blank" class="github-button" style="padding: 8px 20px; cursor: pointer; transition: all 0.3s ease; display: inline-block; background-color: #e8f2f9; color: #357abd; border-radius: 20px; box-shadow: 0 2px 4px rgba(0, 0, 0, 0.1); text-decoration: none; font-weight: 600; margin: 0 5px;">🐙 GitHub</a>
        </div>
    </div>
    {{range .Schemas}}
    <div class="schema-card">
        <div class="test-buttons-container">
            <div class="left-button">
                <button class="test-button" onclick="testSchema('{{$.SubjectName}}', {{.Version}}, {{.Id}})">Test against this schema</button>
            </div>
            <div class="right-button">
                <button class="test-button" onclick="handleValidatePayload(this)">Test against this payload</button>
            </div>
        </div>
        <div class="property">
            <span class="property-label">Version:</span>
            <div class="property-value">
                <span class="icon-badge icon-badge-version">🔢 {{.Version}}</span>
            </div>
        </div>
        <div class="property">
            <span class="property-label">ID:</span>
            <div class="property-value">
                <span class="icon-badge icon-badge-id">🆔 {{.Id}}</span>
            </div>
        </div>
        <div class="property">
            <span class="property-label">Schema Type:</span>
            <div class="property-value">
                <span class="icon-badge icon-badge-type">📝 {{.SchemaType}}</span>
            </div>
        </div>
        <div class="property">
            <span class="property-label">Schema:</span>
            <div class="schema-content">
                <pre> {{.Schema | formatJSON | html}}</pre>
            </div>
        </div>
    </div>
    {{end}}
    <div class="footer">
        <p>🚀 Global Commerce - Vidar</p>
    </div>

    <script>
        function testSchema(subjectName, version, id) {
            window.location.href = '/test-schema/?topic=' + encodeURIComponent(subjectName) + 
                                 '&version=' + encodeURIComponent(version) + 
                                 '&id=' + encodeURIComponent(id);
        }
        function handleValidatePayload(buttonElement) {
        // Find the schema content within the same schema-card
        const schemaCard = buttonElement.closest('.schema-card');
        const schemaPre = schemaCard.querySelector('.schema-content pre');
        const schemaContent = schemaPre.textContent;
        
        console.log("handleValidatePayload called with schema:", schemaContent);
        sessionStorage.setItem('schemaToValidate', schemaContent);
        sessionStorage.setItem('topicName', '{{$.SubjectName}}');  // Store the topic name
        window.location.href = '/validate-payload';
    }

    </script>
</body>
</html>`

var testSchemaTemplate string = `<!DOCTYPE html>
<html>
<head>
    <title>Test Schema Compatibility</title>
    <style>
        :root {
            --primary-color: #4a90e2;
            --primary-dark: #357abd;
            --primary-light: #e8f2f9;
            --secondary-color: #9b59b6;
            --secondary-light: #f5eef8;
            --text-primary: #2c3e50;
            --text-secondary: #546e7a;
            --background-start: #f0f4f8;
            --background-end: #e8f2f9;
            --card-background: #ffffff;
            --shadow-color: rgba(0, 0, 0, 0.1);
            --transition-speed: 0.25s;
            --transition-fast: 0.15s;
            --transition-slow: 0.4s;
            --ease-out: cubic-bezier(0.25, 0.46, 0.45, 0.94);
            --ease-in-out: cubic-bezier(0.4, 0, 0.2, 1);
            --ease-smooth: cubic-bezier(0.23, 1, 0.32, 1);
            
            /* Badge Colors */
            --badge-success-bg: #e3f9e5;
            --badge-success-text: #1e8e3e;
            --badge-error-bg: #fdeced;
            --badge-error-text: #d93025;
            --badge-warning-bg: #fff8e1;
            --badge-warning-text: #f57c00;
            --badge-info-bg: #e8f0fe;
            --badge-info-text: #1a73e8;
            --badge-neutral-bg: #f5f5f5;
            --badge-neutral-text: #5f6368;
            --badge-type-bg: #f3e5f5;
            --badge-type-text: #9c27b0;
        }

        body {
            font-family: 'Segoe UI', Arial, sans-serif;
            max-width: 1200px;
            margin: 0 auto;
            padding: 20px;
            background: linear-gradient(to bottom, #1a5fb4, #80bdff, #ffffff);
            color: var(--text-primary);
            line-height: 1.6;
            min-height: 100vh;
            position: relative;
            padding-bottom: 80px;
            opacity: 0;
            animation: fadeInBody 0.4s var(--ease-smooth) forwards;
            will-change: opacity, transform;
        }

        @keyframes fadeInBody {
            from {
                opacity: 0;
                transform: translate3d(0, 10px, 0);
            }
            to {
                opacity: 1;
                transform: translate3d(0, 0, 0);
            }
        }

        .header-container {
            text-align: center;
            margin-bottom: 30px;
            padding: 20px;
            background: rgba(255, 255, 255, 0.9);
            border-radius: 15px;
            box-shadow: 0 4px 6px var(--shadow-color);
            backdrop-filter: blur(10px);
            position: relative;
            opacity: 0;
            transform: translate3d(0, -20px, 0);
            animation: slideInHeader 0.5s var(--ease-smooth) 0.1s forwards;
            will-change: opacity, transform;
        }

        @keyframes slideInHeader {
            from {
                opacity: 0;
                transform: translate3d(0, -20px, 0);
            }
            to {
                opacity: 1;
                transform: translate3d(0, 0, 0);
            }
        }

        .header-image, .footer-image, .slack-image, .github-image {
            display: none;
        }

        h1 {
            text-align: center;
            margin: 20px 0;
            font-size: 2.5em;
            text-shadow: 2px 2px 4px var(--shadow-color);
            font-weight: 800;
            letter-spacing: -0.5px;
            display: inline-block;
            background-color: var(--primary-light);
            color: var(--primary-dark);
            padding: 10px 25px;
            border-radius: 25px;
            box-shadow: 0 4px 6px var(--shadow-color);
        }

        .button-container {
            display: flex;
            justify-content: space-between;
            margin-bottom: 20px;
        }

        .back-button {
            background: linear-gradient(135deg, var(--primary-color), var(--primary-dark));
            color: white;
            border: none;
            padding: 8px 20px;
            border-radius: 25px;
            cursor: pointer;
            font-size: 1em;
            font-weight: 600;
            transition: all var(--transition-speed) ease;
            box-shadow: 0 2px 4px var(--shadow-color);
            text-decoration: none;
            position: fixed;
            bottom: 20px;
            left: 20px;
            z-index: 1000;
        }

        .back-button:hover {
            transform: translateY(-2px);
            box-shadow: 0 4px 8px var(--shadow-color);
        }

        .back-button:active {
            transform: translateY(0);
        }

        .test-container {
            background: white;
            border-radius: 8px;
            padding: 20px;
            margin: 20px 0;
            box-shadow: 0 2px 4px rgba(0,0,0,0.1);
            opacity: 0;
            transform: translate3d(0, 20px, 0);
            animation: slideInContainer 0.4s var(--ease-smooth) 0.2s forwards;
            will-change: opacity, transform;
        }

        @keyframes slideInContainer {
            from {
                opacity: 0;
                transform: translate3d(0, 20px, 0);
            }
            to {
                opacity: 1;
                transform: translate3d(0, 0, 0);
            }
        }

        .test-form {
            display: flex;
            flex-direction: column;
            gap: 15px;
        }

        .info-section {
            display: flex;
            flex-wrap: wrap;
            gap: 15px;
            margin-bottom: 15px;
            padding: 15px;
            background: #f8f8f8;
            border-radius: 8px;
        }

        .info-item {
            display: flex;
            align-items: center;
            margin-right: 15px;
        }

        .info-label {
            font-weight: bold;
            margin-right: 8px;
            color: var(--text-secondary);
        }

        textarea {
            width: 100%;
            min-height: 200px;
            padding: 10px;
            border: 1px solid #ddd;
            border-radius: 4px;
            font-family: monospace;
            font-size: 14px;
            resize: vertical;
            transition: transform var(--transition-fast) var(--ease-smooth), border-color var(--transition-fast) var(--ease-smooth);
        }

        textarea:focus {
            border-color: var(--primary-color);
            box-shadow: 0 0 0 2px rgba(74, 144, 226, 0.1);
            transform: translate3d(0, 0, 0) scale(1.005);
            outline: none;
        }

        .submit-button {
            background: linear-gradient(135deg, var(--primary-color), var(--primary-dark));
            color: white;
            border: none;
            padding: 12px 24px;
            border-radius: 25px;
            cursor: pointer;
            font-size: 1em;
            font-weight: 600;
            transition: transform var(--transition-fast) var(--ease-smooth);
            box-shadow: 0 2px 4px var(--shadow-color);
            align-self: flex-start;
            position: relative;
            overflow: hidden;
        }

        .submit-button::before {
            content: '';
            position: absolute;
            top: 0;
            left: -100%;
            width: 100%;
            height: 100%;
            background: linear-gradient(90deg, transparent, rgba(255,255,255,0.2), transparent);
            transition: left 0.4s var(--ease-smooth);
        }

        .submit-button:hover::before {
            left: 100%;
        }

        .submit-button:disabled {
            opacity: 0.6;
            cursor: not-allowed;
            transform: none !important;
        }

        .submit-button:hover:not(:disabled) {
            transform: translate3d(0, -2px, 0) scale(1.01);
        }

        .submit-button:active {
            transform: translateY(0);
        }

        .result-container {
            margin-top: 20px;
            padding: 20px;
            background: #f9f9f9;
            border-radius: 8px;
            border-left: 4px solid var(--primary-color);
            display: none;
            opacity: 0;
            transform: translate3d(0, 15px, 0);
            transition: opacity var(--transition-speed) var(--ease-smooth);
        }

        .result-container.show {
            display: block;
            animation: slideInResult 0.3s var(--ease-smooth) forwards;
        }

        @keyframes slideInResult {
            from {
                opacity: 0;
                transform: translate3d(0, 15px, 0);
            }
            to {
                opacity: 1;
                transform: translate3d(0, 0, 0);
            }
        }

        .result-title {
            font-weight: bold;
            margin-bottom: 10px;
            color: var(--text-primary);
            font-size: 1.2em;
        }

        .result-item {
            margin: 10px 0;
            display: flex;
            align-items: center;
        }

        .result-label {
            font-weight: bold;
            min-width: 150px;
            color: var(--text-secondary);
        }

        .footer {
            position: fixed;
            bottom: 0;
            left: 0;
            right: 0;
            text-align: center;
            padding: 10px;
            background: #ffffff;
            box-shadow: 0 -2px 10px rgba(0, 0, 0, 0.05);
            z-index: 100;
        }

        .footer-image {
            max-width: 100%;
            height: auto;
            display: block;
            margin: 0 auto;
            width: 300px;
        }

        /* Added footer p style */
        .footer p {
            display: inline-block;
            background-color: var(--primary-light);
            color: var(--primary-dark);
            padding: 8px 20px;
            border-radius: 20px;
            box-shadow: 0 2px 4px var(--shadow-color);
            margin: 0; /* Reset default margin */
        }

        /* Badge styles */
        .icon-badge {
            display: inline-flex;
            align-items: center;
            padding: 4px 10px;
            border-radius: 12px;
            font-size: 0.85em;
            font-weight: 600;
            gap: 4px;
            box-shadow: 0 1px 2px rgba(0,0,0,0.1);
        }

        .icon-badge-text {
            margin-left: 4px;
        }

        .icon-badge-true {
            background-color: var(--badge-success-bg);
            color: var(--badge-success-text);
            border: 1px solid rgba(30, 142, 62, 0.2);
        }

        .icon-badge-false {
            background-color: var(--badge-error-bg);
            color: var(--badge-error-text);
            border: 1px solid rgba(217, 48, 37, 0.2);
        }

        .icon-badge-backward {
            background-color: var(--badge-warning-bg);
            color: var(--badge-warning-text);
            border: 1px solid rgba(245, 124, 0, 0.2);
        }

        .icon-badge-forward {
            background-color: var(--badge-info-bg);
            color: var(--badge-info-text);
            border: 1px solid rgba(26, 115, 232, 0.2);
        }

        .icon-badge-full {
            background-color: var(--badge-type-bg);
            color: var(--badge-type-text);
            border: 1px solid rgba(156, 39, 176, 0.2);
        }

        .icon-badge-type {
            background-color: var(--badge-type-bg);
            color: var(--badge-type-text);
            border: 1px solid rgba(156, 39, 176, 0.2);
        }

        .icon-badge-none {
            background-color: var(--badge-neutral-bg);
            color: var(--badge-neutral-text);
            border: 1px solid rgba(95, 99, 104, 0.2);
        }

        .icon-badge-warning {
            background-color: var(--badge-warning-bg);
            color: var(--badge-warning-text);
            border: 1px solid rgba(245, 124, 0, 0.2);
        }

        .icon-badge-subject {
            background-color: var(--badge-info-bg);
            color: var(--badge-info-text);
            border: 1px solid rgba(26, 115, 232, 0.2);
        }

        .icon-badge-version {
            background-color: var(--badge-type-bg);
            color: var(--badge-type-text);
            border: 1px solid rgba(156, 39, 176, 0.2);
        }

        .icon-badge-id {
            background-color: var(--badge-neutral-bg);
            color: var(--badge-neutral-text);
            border: 1px solid rgba(95, 99, 104, 0.2);
        }
        .slack-button {
            padding: 8px 20px;
            cursor: pointer;
            transition: transform var(--transition-speed) ease;
            display: inline-block;
            background-color: var(--primary-light);
            color: var(--primary-dark);
            border-radius: 20px;
            box-shadow: 0 2px 4px var(--shadow-color);
            text-decoration: none;
            font-weight: 600;
        }

        .slack-button:hover {
            transform: scale(1.05);
        }

        .slack-button img {
            height: 40px;
        }
        .github-button {
            padding: 8px 20px;
            cursor: pointer;
            transition: transform var(--transition-speed) ease;
            display: inline-block;
            background-color: var(--primary-light);
            color: var(--primary-dark);
            border-radius: 20px;
            box-shadow: 0 2px 4px var(--shadow-color);
            text-decoration: none;
            font-weight: 600;
        }

        .github-button:hover {
            transform: scale(1.05);
        }

        .github-button img {
            height: 40px;
            width: auto;
        }
        .buttons-container {
            display: flex;
            justify-content: space-between;
            width: 100%;
            margin-top: 15px;
        }
        
        /* Override the existing submit-button margin/alignment */
        .submit-button {
            margin: 0;
            align-self: auto;
        }
        .schema-content {
            background: #f8f8f8;
            padding: 15px;
            border-radius: 4px;
            white-space: pre-wrap;
            font-family: monospace;
            overflow-x: auto;
            margin: 0 15px;
            width: calc(100% - 30px);
            box-sizing: border-box;
        }
        
        .schema-content pre {
            margin: 0;
            padding: 0;
            white-space: pre-wrap;
            word-wrap: break-word;
            font-family: 'Consolas', 'Monaco', 'Courier New', monospace;
            font-size: 14px;
            line-height: 1.5;
        }
        .property-value {
            display: flex;
            align-items: center;
            gap: 8px;
        }
        
        /* Alignment for schema content */
        .property:has(.schema-content) {
            align-items: flex-start;
        }
        
        .property:has(.schema-content) .property-label {
            margin-top: 0;
        }
        .property-label {
            font-weight: 600;
            color: var(--primary-dark);
            min-width: 150px;
            padding: 5px 10px;
            background-color: var(--primary-light);
            border-radius: 4px;
            margin-right: 10px;
            margin-top: 0;
        }
        
        .property {
            margin: 12px 0;
            color: var(--text-secondary);
            display: flex;
            align-items: flex-start;
        }
    </style>
</head>
<body>
    <div class="header-container">
        <a href="/schema/?topic={{.SubjectName}}" class="back-button">Back to Schema View</a>
        <h1>✨ Kafka Schema Dashboard ✨</h1>
        <div class="header-stats">
            <a href="https://slack.com" target="_blank" class="slack-button" style="padding: 8px 20px; cursor: pointer; transition: all 0.3s ease; display: inline-block; background-color: #e8f2f9; color: #357abd; border-radius: 20px; box-shadow: 0 2px 4px rgba(0, 0, 0, 0.1); text-decoration: none; font-weight: 600; margin: 0 5px;">🔗 Slack</a>
            <a href="https://www.lemonde.fr" target="_blank" class="github-button" style="padding: 8px 20px; cursor: pointer; transition: all 0.3s ease; display: inline-block; background-color: #e8f2f9; color: #357abd; border-radius: 20px; box-shadow: 0 2px 4px rgba(0, 0, 0, 0.1); text-decoration: none; font-weight: 600; margin: 0 5px;">🐙 GitHub</a>
        </div>
    </div>

    <div class="test-container">
        <div class="info-section">
            <div class="info-item">
                <span class="info-label">Subject:</span>
                <span class="icon-badge icon-badge-subject">📋 {{.SubjectName}}</span>
            </div>
            <div class="info-item">
                <span class="info-label">Version:</span>
                <span class="icon-badge icon-badge-version">🔢 {{.Version}}</span>
            </div>
            <div class="info-item">
                <span class="info-label">ID:</span>
                <span class="icon-badge icon-badge-id">🆔 {{.SchemaID}}</span>
            </div>
        </div>
        <div class="property" style="width: 100%">
            <span class="property-label">Schema:</span>
            <div class="schema-content">
                <pre>{{.Schema | formatJSON | html}}</pre>
            </div>
        </div>
        <div class="test-form">
            <div class="property" style="width: 100%; margin-bottom: 10px;">
                <span class="property-label">Enter JSON to test compatibility 📝</span>
            </div>
            <textarea id="testJson" placeholder="Paste your JSON here..."></textarea>
            <div class="buttons-container">
                <button id="testButton" class="submit-button">Test compatibility of new schema against this schema</button>
                <button id="testButton2" class="submit-button">Test compatibility of payload against this schema</button>
            </div>
        </div>
        <div id="resultContainer" class="result-container">
            <div class="result-title">Compatibility Test Results 📊</div>
            <div class="result-item">
                <span class="result-label">Compatibility:</span>
                <span id="compatibilityResult"></span>
            </div>
            <div class="result-item">
                <span class="result-label">HTTP Status:</span>
                <span id="statusResult"></span>
            </div>
            <div class="result-item">
                <span class="result-label">Error Code:</span>
                <span id="errorCodeResult"></span>
            </div>
            <div class="result-item">
                <span class="result-label">Message:</span>
                <span id="messageResult"></span>
            </div>
        </div>
    </div>

    <div class="footer">
        <p>🚀 Global Commerce - Vidar</p>
    </div>

    <script>
        // Wait for DOM to be fully loaded before attaching event listeners
        document.addEventListener('DOMContentLoaded', function() {
            document.getElementById('testButton').addEventListener('click', testSchema);
            document.getElementById('testButton2').addEventListener('click', testPayload);
        });
        
        // Shared function to display validation results for both schema and payload tests
        function displayValidationResult(data) {
            // Determine badge classes based on response values
            let compatibilityBadgeClass = "icon-badge-none";
            
            // Handle is_compatible from both schema and payload testing
            if (data.is_compatible === true) {
                compatibilityBadgeClass = "icon-badge-true";
            } else if (data.is_compatible === false) {
                compatibilityBadgeClass = "icon-badge-false";
            } else if (data.is_compatible === "Invalid Request") {
                // Special case for validation errors
                compatibilityBadgeClass = "icon-badge-warning";
            } else {
                compatibilityBadgeClass = "icon-badge-warning";
            }

            let statusBadgeClass = "icon-badge-none";
            // Handle both numeric status codes and string status messages
            if (typeof data.http_status === 'number') {
            if (data.http_status >= 400) {
                statusBadgeClass = "icon-badge-false";
            } else if (data.http_status >= 300) {
                statusBadgeClass = "icon-badge-warning";
            } else if (data.http_status >= 200) {
                statusBadgeClass = "icon-badge-true";
                }
            } else if (data.http_status === "Request not sent") {
                statusBadgeClass = "icon-badge-warning";
            }

            let errorBadgeClass = "icon-badge-none";
            // Handle both numeric and string error codes
            if (typeof data.error_code === 'number' && data.error_code > 0) {
                errorBadgeClass = "icon-badge-false";
            } else if (typeof data.error_code === 'string') {
                if (data.error_code === "SCHEMA_VALIDATION_SUCCESS") {
                errorBadgeClass = "icon-badge-true";
                } else if (data.error_code === "INVALID_JSON") {
                    errorBadgeClass = "icon-badge-warning";
                } else {
                    errorBadgeClass = "icon-badge-false";
                }
            }

            let messageBadgeClass = "icon-badge-none";
            if (data.message && data.message !== "None") {
                if (data.is_compatible === false) {
                    messageBadgeClass = "icon-badge-false";
                } else if (data.is_compatible === true) {
                    messageBadgeClass = "icon-badge-true";
                } else if (data.message.includes("Invalid JSON")) {
                    messageBadgeClass = "icon-badge-warning";
                }
            }
            
            // Update the compatibility result with appropriate text
            let compatText = 'Unknown';
            if (data.is_compatible === true) {
                compatText = 'Compatible';
            } else if (data.is_compatible === false) {
                compatText = 'Not Compatible';
            } else if (data.is_compatible === "Invalid Request") {
                compatText = 'Invalid JSON Input';
            } else {
                compatText = 'Undefined';
            }
            
            document.getElementById('compatibilityResult').innerHTML = 
                '<span class="icon-badge ' + compatibilityBadgeClass + '">' + compatText + '</span>';
            
            // Update the HTTP status
            document.getElementById('statusResult').innerHTML = 
                '<span class="icon-badge ' + statusBadgeClass + '">' + data.http_status + '</span>';
            
            // Update the error code display
            let errorDisplay = 'None';
            if (typeof data.error_code === 'number') {
                errorDisplay = data.error_code === 0 ? 'None' : data.error_code;
            } else if (typeof data.error_code === 'string') {
                errorDisplay = data.error_code;
            }
            
            document.getElementById('errorCodeResult').innerHTML = 
                '<span class="icon-badge ' + errorBadgeClass + '">' + errorDisplay + '</span>';
            
            // Update the message
            const messageDisplay = (data.message && data.message !== "None") ? data.message : 'None';
            document.getElementById('messageResult').innerHTML = 
                '<span class="icon-badge ' + messageBadgeClass + '">' + messageDisplay + '</span>';

            // Show the result container with animation
            const resultContainer = document.getElementById('resultContainer');
            resultContainer.style.display = 'block';
            resultContainer.classList.add('show');
        }
        
function testPayload() {
    const testJsonText = document.getElementById('testJson').value;
    const id = "{{.SchemaID}}";  // Use the template variable, not hardcoded "1"
    
    // Show loading state
    const testButton2 = document.getElementById('testButton2');
    const originalButtonText = testButton2.textContent;
    testButton2.textContent = 'Testing...';
    testButton2.disabled = true;

    // Validate JSON input first
    try {
        // Just attempt to parse it to check for syntax validity
        JSON.parse(testJsonText);
    } catch (error) {
        console.error("Invalid JSON!", error);
        
        // Reset button state
        testButton2.textContent = originalButtonText;
        testButton2.disabled = false;
        
        // Display validation error to the user
        displayValidationResult({
            is_compatible: "Invalid Request",
            http_status: "Request not sent",
            error_code: "INVALID_JSON",
            message: "Invalid JSON format: " + error.message
        });
        
        return;
    }

    // Prepare the request
    const url = '/test-payload?id=' + encodeURIComponent(id);
    const requestBody = JSON.stringify({
        payload: testJsonText
    });
    
    // Make the request
    fetch(url, {
        method: 'POST',
        headers: {
            'Content-Type': 'application/json'
        },
        body: requestBody
    })
    .then(response => response.json())
    .then(data => {
        // Reset button state
        testButton2.textContent = originalButtonText;
        testButton2.disabled = false;
        
        // Map is_valid to is_compatible for consistency 
        // if the server returns is_valid instead of is_compatible
        if (data.is_valid !== undefined && data.is_compatible === undefined) {
            data.is_compatible = data.is_valid;
        }
        
        // Let the display function handle the response as-is
        displayValidationResult(data);
    })
    .catch(error => {
        // Only handle network or parse errors
        console.error("Network or parse error:", error);
        testButton2.textContent = originalButtonText;
        testButton2.disabled = false;
        
        // Create a minimal error response
        displayValidationResult({
            is_compatible: false,
            http_status: 500,
            error_code: "NETWORK_ERROR", 
            message: "Network or parsing error occurred"
        });
    });
}

    function testSchema() {
    const testJsonText = document.getElementById('testJson').value;
    const subject = "{{.SubjectName}}";
    const version = "{{.Version}}";
    const id = "{{.SchemaID}}";

    // Show loading state
    const testButton = document.getElementById('testButton');
    const originalButtonText = testButton.textContent;
    testButton.textContent = 'Testing...';
    testButton.disabled = true;

    let parsedJson;
    try {
        parsedJson = JSON.parse(testJsonText);
    } catch (error) {
        console.error("Invalid JSON!", error);
        
        // Reset button state
        testButton.textContent = originalButtonText;
        testButton.disabled = false;
        
        // Display validation error to the user
        displayValidationResult({
            is_compatible: "Invalid Request",
            http_status: "Request not sent",
            error_code: "INVALID_JSON",
            message: "Invalid JSON format: " + error.message
        });
        
        return;
    }
    
    fetch('/test-schema/', {
        method: 'POST',
        headers: {
            'Content-Type': 'application/json'
        },
        body: JSON.stringify({
            subject: subject,
            version: version,
            id: id,
            json: parsedJson
        })
    })
    .then(response => response.json())
    .then(data => {
        // Reset button
        testButton.textContent = originalButtonText;
        testButton.disabled = false;
        
        // Map is_valid to is_compatible for consistency 
        // if the server returns is_valid instead of is_compatible
        if (data.is_valid !== undefined && data.is_compatible === undefined) {
            data.is_compatible = data.is_valid;
        }
        
        // Use the shared displayValidationResult function with data as-is
        displayValidationResult(data);
    })
    .catch(error => {
        // Only handle network or parse errors
        console.error("Network or parse error:", error);
        testButton.textContent = originalButtonText;
        testButton.disabled = false;
        
        // Create a minimal error response
        displayValidationResult({
            is_compatible: false,
            http_status: 500,
            error_code: "NETWORK_ERROR",
            message: "Network or parsing error occurred"
        });
    });
}
    </script>
</body>
</html>`
